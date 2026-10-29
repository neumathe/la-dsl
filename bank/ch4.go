package bank

import (
	"fmt"

	"github.com/neumathe/la-dsl/dsl"
)

func buildChapter4_8() dsl.Problem {
	k := "Chapter4_8"
	ids := BlankIDs(k, 12)
	// 通解 = η₁ + k₁(η₂-η₁) + k₂(η₃-η₁)，其中 η₂-η₁ 和 η₃-η₁ 是基础解系向量
	ja := &dsl.AnswerJudgeSpec{Kind: "affine_rational", AffineGroup: "p0", MatrixVar: "A", BVecVar: "b2"}
	// ξ1,ξ2 只需张成同一解空间（任一组基础解系均判对）。
	j1 := &dsl.AnswerJudgeSpec{Kind: "span_vectors", SpanGroup: "xi", SpanVector: 1}
	j2 := &dsl.AnswerJudgeSpec{Kind: "span_vectors", SpanGroup: "xi", SpanVector: 2}
	fds := []dsl.AnswerFieldDef{
		{ID: ids[0], Expr: "eta1[1]", Judge: ja}, {ID: ids[1], Expr: "eta1[2]", Judge: ja},
		{ID: ids[2], Expr: "eta1[3]", Judge: ja}, {ID: ids[3], Expr: "eta1[4]", Judge: ja},
		{ID: ids[4], Expr: "nb1[1]", Judge: j1}, {ID: ids[5], Expr: "nb1[2]", Judge: j1},
		{ID: ids[6], Expr: "nb1[3]", Judge: j1}, {ID: ids[7], Expr: "nb1[4]", Judge: j1},
		{ID: ids[8], Expr: "nb12[1]", Judge: j2}, {ID: ids[9], Expr: "nb12[2]", Judge: j2},
		{ID: ids[10], Expr: "nb12[3]", Judge: j2}, {ID: ids[11], Expr: "nb12[4]", Judge: j2},
	}
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`设四元线性方程组 $Ax=b$ 系数矩阵的秩 $R(A)=2$，且向量 $\alpha_1={{eta1}}$，$\alpha_2={{eta2}}$，$\alpha_3={{eta3}}$ 都是该方程组的解，则该方程组的通解是 $x=\eta+k_1\xi_1+k_2\xi_2$，依次填写 $\eta,\xi_1,\xi_2$ 的分量（$\eta$ 可填任一特解，$\xi_1,\xi_2$ 可填任一组基础解系）：%s`,
			joinBlankPlaceholders(ids)),
		Variables: map[string]dsl.Variable{
			// A 不出现在题面，仅用于仿射判分；L·U 构造保证基础解系为整数。
			"A":  {Kind: "matrix", Rows: 2, Cols: 4, Generator: map[string]interface{}{"rule": "ch34_rank_r_lu", "rank_set": []interface{}{2}, "pivot_unit": true, "u_min": -3, "u_max": 3, "l_min": -2, "l_max": 2, "entry_max": 20, "null_max": 9, "no_parallel": true}},
			"x0": {Kind: "vector", Size: 4, Generator: map[string]interface{}{"rule": "range", "min": -5, "max": 5}},
		},
		Derived: map[string]string{
			"b2":   "A * x0",
			"nb1":  "nullbasis_vec(A,1)",
			"nb2":  "nullbasis_vec(A,2)",
			"nb12": "vecadd(nb1,nb2)",
			"eta1": "x0",
			"eta2": "vecadd(x0,nb1)",
			"eta3": "vecadd(x0,nb12)",
		},
		Render: map[string]string{"eta1": "eta1", "eta2": "eta2", "eta3": "eta3"},
		Answer: dsl.AnswerSchema{FieldDefs: fds},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 非齐次方程组两个解之差是对应齐次方程组 $Ax=0$ 的解。$R(A)=2$、未知数 4 个，基础解系含 $4-2=2$ 个向量；只要 $\alpha_2-\alpha_1$ 与 $\alpha_3-\alpha_1$ 线性无关，它们就是一组基础解系，整个过程不需要知道 $A$。

**步骤 1：** 特解取 $\eta=\alpha_1={{eta1}}$（取 $\alpha_2$ 或 $\alpha_3$ 也对）。

**步骤 2：** $\xi_1=\alpha_2-\alpha_1={{nb1}}$，$\xi_2=\alpha_3-\alpha_1={{nb12}}$，两者不成比例，线性无关。

**步骤 3：** 通解 $x={{eta1}}+k_1{{nb1}}+k_2{{nb12}}$，$k_1,k_2\in\mathbb{R}$。`,
		},
	}
}

func buildChapter4_3_1() dsl.Problem { return homBasis4x5("Chapter4_3_1") }
func buildChapter4_3_2() dsl.Problem { return homBasis4x5("Chapter4_3_2") }
func buildChapter4_3_3() dsl.Problem { return homBasis4x5("Chapter4_3_3") }

func homBasis4x5(key string) dsl.Problem {
	ids := BlankIDs(key, 20)
	fds := make([]dsl.AnswerFieldDef, 0, 20)
	for g := 1; g <= 4; g++ {
		// 任一组基础解系均判对：各 ξ 合起来张成同一解空间即可。
		j := &dsl.AnswerJudgeSpec{Kind: "span_vectors", SpanGroup: "xi", SpanVector: g}
		for i := 1; i <= 5; i++ {
			k := (g-1)*5 + i
			fds = append(fds, dsl.AnswerFieldDef{
				ID:    ids[k-1],
				Expr:  fmt.Sprintf("ch34_nullcomp(A,%d,%d)", g, i),
				Judge: j,
			})
		}
	}
	return dsl.Problem{
		ID:      ProblemID(key),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`齐次线性方程组 ${{eq}}$ 的一个基础解系是 $\xi_1,\xi_2,\xi_3,\xi_4$，从左至右依次填写各分量（任一组基础解系均可；多余的向量各分量填 0 或不填）：%s`,
			joinBlankPlaceholders(ids)),
		Variables: map[string]dsl.Variable{
			// 与原题一致：A=L·U（U 为主元为 1 的行阶梯形），秩 2~4，行最简形与基础解系均为整数；
			// 学生需先由秩判断基础解系含几个向量。
			"A": {Kind: "matrix", Rows: 4, Cols: 5, Generator: map[string]interface{}{"rule": "ch34_rank_r_lu", "rank_set": []interface{}{2, 3, 4}, "pivot_unit": true, "u_min": -3, "u_max": 3, "l_min": -2, "l_max": 2, "entry_max": 30, "null_max": 60, "l_first_nonzero": true, "no_parallel": true}},
		},
		Derived: map[string]string{"z": "zero_vec(4)", "eq": "cases_title(A,z)", "R": "ch34_rref_int(A)"},
		Render:  map[string]string{"eq": "eq"},
		Answer:  dsl.AnswerSchema{FieldDefs: fds},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 对系数矩阵做初等行变换化为行最简形，秩 $r$ 决定基础解系含 $5-r$ 个向量；令自由变量依次取单位向量，从行最简形直接读出基础解系。本题各步消元倍数都是整数，行最简形也是整数矩阵。

**步骤 1：** 系数矩阵 $A={{A}}$ 化为行最简形
$$A\to{{R}}$$
$\mathrm{rank}(A)={{expr:rank(A)}}$，故基础解系含 $5-{{expr:rank(A)}}={{expr:nullity(A)}}$ 个向量，其余的空填 0。

**步骤 2：** 非主元列对应自由变量。依次令一个自由变量为 1、其余为 0，主元变量等于行最简形中该列元素的相反数，得到
- $\xi_1=({{expr:ch34_nullcomp(A,1,1)}},{{expr:ch34_nullcomp(A,1,2)}},{{expr:ch34_nullcomp(A,1,3)}},{{expr:ch34_nullcomp(A,1,4)}},{{expr:ch34_nullcomp(A,1,5)}})^T$
- $\xi_2=({{expr:ch34_nullcomp(A,2,1)}},{{expr:ch34_nullcomp(A,2,2)}},{{expr:ch34_nullcomp(A,2,3)}},{{expr:ch34_nullcomp(A,2,4)}},{{expr:ch34_nullcomp(A,2,5)}})^T$
- $\xi_3=({{expr:ch34_nullcomp(A,3,1)}},{{expr:ch34_nullcomp(A,3,2)}},{{expr:ch34_nullcomp(A,3,3)}},{{expr:ch34_nullcomp(A,3,4)}},{{expr:ch34_nullcomp(A,3,5)}})^T$
- $\xi_4=({{expr:ch34_nullcomp(A,4,1)}},{{expr:ch34_nullcomp(A,4,2)}},{{expr:ch34_nullcomp(A,4,3)}},{{expr:ch34_nullcomp(A,4,4)}},{{expr:ch34_nullcomp(A,4,5)}})^T$

（全为 0 的向量表示多余的空。）`,
		},
	}
}

func buildChapter4_1() dsl.Problem {
	k := "Chapter4_1"
	ids := BlankIDs(k, 5)
	jb := &dsl.AnswerJudgeSpec{Kind: "sorted_basis_columns", BasisGroup: "bc41", MatrixVar: "M", Ncols: 4}
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`由向量组 ${{cols}}$ 生成的线性空间 $L(\alpha_1,\alpha_2,\alpha_3,\alpha_4)$ 的维数是 ____，一组基可取为 $\alpha_{i_1},\alpha_{i_2},\ldots$（下标由小到大，多余的空填 0）。依次填写维数与下标：%s`,
			joinBlankPlaceholders(ids)),
		Variables: map[string]dsl.Variable{
			// 与原题一致：M=L·U 构造，秩 2 或 3，主元列随机（含第 1 列），行最简形为整数。
			"M": {Kind: "matrix", Rows: 4, Cols: 4, Generator: map[string]interface{}{"rule": "ch34_rank_r_lu", "rank_set": []interface{}{2, 3}, "pivot_unit": true, "u_min": -3, "u_max": 3, "l_min": -2, "l_max": 2, "entry_max": 20, "l_first_nonzero": true, "no_parallel": true}},
		},
		Derived: map[string]string{"r": "rank(M)", "piv": "basis_cols(M)", "R": "ch34_rref_int(M)", "cols": `ch34_cols_title(M,\alpha)`},
		Render:  map[string]string{"cols": "cols"},
		Answer: dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{
			{ID: ids[0], Expr: "r"},
			{ID: ids[1], Expr: "piv[1]", Judge: jb},
			{ID: ids[2], Expr: "piv[2]", Judge: jb},
			{ID: ids[3], Expr: "piv[3]", Judge: jb},
			{ID: ids[4], Expr: "piv[4]", Judge: jb},
		}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** $\dim L(\alpha_1,\ldots,\alpha_4)$ 等于向量组的秩，向量组的任一极大线性无关组都是 $L$ 的一组基。以 $\alpha_i$ 为列作矩阵，化为行最简形，主元列即为一组基。

**步骤 1：** $M=(\alpha_1,\alpha_2,\alpha_3,\alpha_4)={{M}}$，初等行变换化为行最简形
$$M\to{{R}}$$

**步骤 2：** 非零行有 {{r}} 行，故 $\dim L={{r}}$。

**步骤 3：** 主元列下标为 {{expr:piv[1]}}, {{expr:piv[2]}}, {{expr:piv[3]}}, {{expr:piv[4]}}（0 表示多余的空），对应向量即为一组基（基不唯一，任意 {{r}} 个线性无关的 $\alpha_i$ 都可以）。`,
		},
	}
}

func buildChapter4_4() dsl.Problem {
	k := "Chapter4_4"
	id := BlankIDs(k, 1)[0]
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title:   fmt.Sprintf(`设 $A={{A}}$ 为三阶方阵，齐次方程组 $Ax=0$ 有非零解，求参数 $\lambda={{blank:%s}}`, id),
		Variables: map[string]dsl.Variable{
			"A": {
				Kind: "matrix", Rows: 3, Cols: 3,
				Generator: map[string]interface{}{
					"rule": "lambda_linear_det_zero", "param_var": "lambda",
					"param_row": 3, "param_col": 3,
					"entry_min": -4, "entry_max": 4, "lambda_min": -10, "lambda_max": 10,
					"max_attempts": 120,
				},
			},
		},
		Render: map[string]string{"A": "lambda_bmatrix(A)"},
		Answer: dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{{ID: id, Expr: "lambda"}}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 齐次方程组 $Ax=0$ 有非零解的充要条件是系数行列式为零，即 $\det(A)=0$。矩阵 $A$ 中含参数 $\lambda$（位于第 $(3,3)$ 位置），解方程 $\det(A)=0$ 即可求出 $\lambda$。

**步骤 1：** 系数矩阵 $A={{A}}$，其中 $\lambda$ 为待求参数。

**步骤 2：** 计算行列式 $\det(A)={{expr:det(A)}}$。由于 $\lambda$ 只出现在一个位置，行列式关于 $\lambda$ 是线性的，展开后得到关于 $\lambda$ 的一次方程。

**步骤 3：** 令 $\det(A)=0$，解出 $\lambda={{expr:lambda}}$。`,
		},
	}
}

func buildChapter4_2() dsl.Problem {
	k := "Chapter4_2"
	ids := BlankIDs(k, 3)
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`向量 $\beta={{beta}}$ 在基 ${{cols}}$ 下的坐标为：%s`,
			joinBlankPlaceholders(ids)),
		Variables: map[string]dsl.Variable{
			// 与原题一致：先定整数坐标 x，再算 β=Bx；B 为一般可逆矩阵（非三角）。
			"B": {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{"rule": "full_rank", "min": -4, "max": 4}},
			"x": {Kind: "vector", Size: 3, Generator: map[string]interface{}{"rule": "range", "min": -5, "max": 5}},
		},
		Derived: map[string]string{"beta": "B * x", "cols": `ch34_cols_title(B,\alpha)`},
		Render:  map[string]string{"beta": "beta", "cols": "cols"},
		Answer: dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{
			{ID: ids[0], Expr: "x[1]"}, {ID: ids[1], Expr: "x[2]"}, {ID: ids[2], Expr: "x[3]"},
		}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 坐标 $x=(x_1,x_2,x_3)^T$ 满足 $x_1\alpha_1+x_2\alpha_2+x_3\alpha_3=\beta$，即解方程组 $Bx=\beta$（$B$ 的列为基向量）。$|B|={{expr:det(B)}}\neq0$，解唯一，对增广矩阵消元即可，本题坐标为整数。

**步骤 1：** 增广矩阵 $(B\,|\,\beta)$，其中 $B={{B}}$，$\beta={{beta}}$。

**步骤 2：** 初等行变换化为行最简形，读出 $x={{x}}$。

**步骤 3（验算）：** $({{expr:x[1]}})\alpha_1+({{expr:x[2]}})\alpha_2+({{expr:x[3]}})\alpha_3={{beta}}$。

**答案：** 坐标为 $({{expr:x[1]}},{{expr:x[2]}},{{expr:x[3]}})^T$。`,
		},
	}
}

func buildChapter4_5_1() dsl.Problem { return nonHom12("Chapter4_5_1") }
func buildChapter4_5_2() dsl.Problem { return nonHom12("Chapter4_5_2") }

func nonHom12(key string) dsl.Problem {
	ids := BlankIDs(key, 12)
	ja := &dsl.AnswerJudgeSpec{Kind: "affine_rational", AffineGroup: "eta", MatrixVar: "A", BVecVar: "b2"}
	// 任一组基础解系均判对：ξ1,ξ2 张成同一解空间即可。
	j1 := &dsl.AnswerJudgeSpec{Kind: "span_vectors", SpanGroup: "z", SpanVector: 1}
	j2 := &dsl.AnswerJudgeSpec{Kind: "span_vectors", SpanGroup: "z", SpanVector: 2}
	fds := []dsl.AnswerFieldDef{
		{ID: ids[0], Expr: "eta[1]", Judge: ja}, {ID: ids[1], Expr: "eta[2]", Judge: ja},
		{ID: ids[2], Expr: "eta[3]", Judge: ja}, {ID: ids[3], Expr: "eta[4]", Judge: ja},
		{ID: ids[4], Expr: "ch34_nullcomp(A,1,1)", Judge: j1},
		{ID: ids[5], Expr: "ch34_nullcomp(A,1,2)", Judge: j1},
		{ID: ids[6], Expr: "ch34_nullcomp(A,1,3)", Judge: j1},
		{ID: ids[7], Expr: "ch34_nullcomp(A,1,4)", Judge: j1},
		{ID: ids[8], Expr: "ch34_nullcomp(A,2,1)", Judge: j2},
		{ID: ids[9], Expr: "ch34_nullcomp(A,2,2)", Judge: j2},
		{ID: ids[10], Expr: "ch34_nullcomp(A,2,3)", Judge: j2},
		{ID: ids[11], Expr: "ch34_nullcomp(A,2,4)", Judge: j2},
	}
	// 与原题一致：4_5_1 为 3×4、秩 2（第 3 个方程是前两个的组合）；4_5_2 为 3×4、秩 3。
	rank := 2
	if key == "Chapter4_5_2" {
		rank = 3
	}
	return dsl.Problem{
		ID:      ProblemID(key),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`线性方程组 ${{eq}}$ 的一个特解为 $\eta$，对应齐次方程组的一个基础解系为 $\xi_1,\xi_2$，从左至右依次填写各分量（$\eta$ 可填任一特解，$\xi_i$ 可填任一组基础解系；多余的向量各分量填 0 或不填）：%s`,
			joinBlankPlaceholders(ids)),
		Variables: map[string]dsl.Variable{
			// A=L·U（主元为 1），行最简形为整数；η 只在主元位置非零，即「自由变量取 0」的特解。
			"A":  {Kind: "matrix", Rows: 3, Cols: 4, Generator: map[string]interface{}{"rule": "ch34_rank_r_lu", "rank_set": []interface{}{rank}, "pivot_unit": true, "u_min": -3, "u_max": 3, "l_min": -2, "l_max": 2, "entry_max": 20, "null_max": 40, "l_first_nonzero": true, "no_parallel": true}},
			"x0": {Kind: "vector", Size: 4, Generator: map[string]interface{}{"rule": "range", "min": -5, "max": 5}},
		},
		Derived: map[string]string{
			"eta": "ch34_free_zero(A,x0)",
			"b2":  "A * eta",
			"eq":  "cases_title(A,b2)",
			"R":   "ch34_rref_int(A)",
		},
		Render: map[string]string{"eq": "eq"},
		Answer: dsl.AnswerSchema{FieldDefs: fds},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 对增广矩阵 $(A\,|\,b)$ 做初等行变换化为行最简形：令自由变量全为 0 读出特解 $\eta$；再令自由变量依次取单位向量，读出齐次方程组的基础解系。本题各步消元倍数为整数，行最简形是整数矩阵。

**步骤 1：** 系数矩阵 $A={{A}}$，$b={{b2}}$。$A$ 的行最简形为
$$A\to{{R}}$$
$\mathrm{rank}(A)=\mathrm{rank}(A\,|\,b)={{expr:rank(A)}}$，方程组有解，基础解系含 $4-{{expr:rank(A)}}={{expr:nullity(A)}}$ 个向量（多余的空填 0）。

**步骤 2：** 增广矩阵同样化简后，令自由变量取 0，得特解
$$\eta={{eta}}$$

**步骤 3：** 令自由变量依次取单位向量，主元变量取行最简形中对应列元素的相反数：
- $\xi_1=({{expr:ch34_nullcomp(A,1,1)}},{{expr:ch34_nullcomp(A,1,2)}},{{expr:ch34_nullcomp(A,1,3)}},{{expr:ch34_nullcomp(A,1,4)}})^T$
- $\xi_2=({{expr:ch34_nullcomp(A,2,1)}},{{expr:ch34_nullcomp(A,2,2)}},{{expr:ch34_nullcomp(A,2,3)}},{{expr:ch34_nullcomp(A,2,4)}})^T$

**步骤 4：** 通解为 $x=\eta+k_1\xi_1+k_2\xi_2$（基础解系只有一个向量时去掉 $k_2\xi_2$）。`,
		},
	}
}

func buildChapter4_7() dsl.Problem {
	k := "Chapter4_7"
	ids := BlankIDs(k, 8)
	ja := &dsl.AnswerJudgeSpec{Kind: "affine_rational", AffineGroup: "xp", MatrixVar: "A4", BVecVar: "b4"}
	jn := &dsl.AnswerJudgeSpec{Kind: "rational_line", LineGroup: "ker"}
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`设 $\alpha_1,\alpha_2,\alpha_3,\alpha_4$ 都是 $n$ 维列向量，且 $\alpha_1,\alpha_2,\alpha_3$ 线性无关，$\alpha_4={{c_combo}}$，若记 $A=(\alpha_1,\alpha_2,\alpha_3,\alpha_4)$，$\beta={{d_combo}}$，则线性方程组 $Ax=\beta$ 的通解是 $x=\eta+k\xi$，依次填写 $\eta$ 与 $\xi$ 的分量（$\xi$ 允许整体乘以非零数不影响判分）：%s`,
			joinBlankPlaceholders(ids)),
		Variables: map[string]dsl.Variable{
			// 与原题一致：完全抽象，只给组合系数。A4=[E₃|c;0] 为 α 坐标下的系数矩阵，仅用于仿射判分。
			"A4": {Kind: "matrix", Rows: 4, Cols: 4, Generator: map[string]interface{}{"rule": "ch34_abstract_dep_4x4", "min": -9, "max": 9}},
			"d":  {Kind: "vector", Size: 4, Generator: map[string]interface{}{"rule": "range", "min": -9, "max": 9}},
			"m1": {Kind: "scalar", Fixed: -1},
		},
		Derived: map[string]string{
			"b4":      "A4 * d",
			"c_combo": `ch34_combo(A4,4,\alpha)`,
			"d_combo": `ch34_combo(d,0,\alpha)`,
		},
		Render: map[string]string{"c_combo": "c_combo", "d_combo": "d_combo"},
		Answer: dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{
			{ID: ids[0], Expr: "d[1]", Judge: ja}, {ID: ids[1], Expr: "d[2]", Judge: ja},
			{ID: ids[2], Expr: "d[3]", Judge: ja}, {ID: ids[3], Expr: "d[4]", Judge: ja},
			{ID: ids[4], Expr: "mget(A4,1,4)", Judge: jn},
			{ID: ids[5], Expr: "mget(A4,2,4)", Judge: jn},
			{ID: ids[6], Expr: "mget(A4,3,4)", Judge: jn},
			{ID: ids[7], Expr: "m1", Judge: jn},
		}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 不需要知道 $\alpha_i$ 的分量。$Ax=x_1\alpha_1+x_2\alpha_2+x_3\alpha_3+x_4\alpha_4$，所以：
- $\beta={{d_combo}}$ 直接说明 $x=({{expr:d[1]}},{{expr:d[2]}},{{expr:d[3]}},{{expr:d[4]}})^T$ 是一个特解；
- $\alpha_4={{c_combo}}$ 即 $({{expr:mget(A4,1,4)}})\alpha_1+({{expr:mget(A4,2,4)}})\alpha_2+({{expr:mget(A4,3,4)}})\alpha_3-\alpha_4=0$，所以 $\xi=({{expr:mget(A4,1,4)}},{{expr:mget(A4,2,4)}},{{expr:mget(A4,3,4)}},-1)^T$ 是 $Ax=0$ 的非零解。

**步骤 1：** $\alpha_1,\alpha_2,\alpha_3$ 线性无关且 $\alpha_4$ 可由它们表示，故 $R(A)=3$，$Ax=0$ 的基础解系只含 $4-3=1$ 个向量，$\xi$ 就是一个基础解系。

**步骤 2：** 通解 $x=({{expr:d[1]}},{{expr:d[2]}},{{expr:d[3]}},{{expr:d[4]}})^T+k({{expr:mget(A4,1,4)}},{{expr:mget(A4,2,4)}},{{expr:mget(A4,3,4)}},-1)^T$，$k\in\mathbb{R}$。`,
		},
	}
}

func buildChapter4_6() dsl.Problem {
	k := "Chapter4_6"
	ids := BlankIDs(k, 22)
	ja := &dsl.AnswerJudgeSpec{Kind: "affine_rational", AffineGroup: "eta46", MatrixVar: "A", BVecVar: "b3"}
	jn := &dsl.AnswerJudgeSpec{Kind: "rational_line", LineGroup: "xi146"}
	fds := []dsl.AnswerFieldDef{
		// λ (1 blank)
		{ID: ids[0], Expr: "param_lambda_val(A)"},
		// μ (1 blank)
		{ID: ids[1], Expr: "param_mu_val(A)"},
		// rank(A) (1 blank)
		{ID: ids[2], Expr: "param_rank_A(A)"},
		// rank(A|b) (1 blank)
		{ID: ids[3], Expr: "param_rank_aug(A)"},
		// RREF 3×4 (12 blanks)
		{ID: ids[4], Expr: "param_rref_comp(A,1,1)"},
		{ID: ids[5], Expr: "param_rref_comp(A,1,2)"},
		{ID: ids[6], Expr: "param_rref_comp(A,1,3)"},
		{ID: ids[7], Expr: "param_rref_comp(A,1,4)"},
		{ID: ids[8], Expr: "param_rref_comp(A,2,1)"},
		{ID: ids[9], Expr: "param_rref_comp(A,2,2)"},
		{ID: ids[10], Expr: "param_rref_comp(A,2,3)"},
		{ID: ids[11], Expr: "param_rref_comp(A,2,4)"},
		{ID: ids[12], Expr: "param_rref_comp(A,3,1)"},
		{ID: ids[13], Expr: "param_rref_comp(A,3,2)"},
		{ID: ids[14], Expr: "param_rref_comp(A,3,3)"},
		{ID: ids[15], Expr: "param_rref_comp(A,3,4)"},
		// 特解 η (3 blanks) + 基础解系 ξ (3 blanks)
		{ID: ids[16], Expr: "param_x0_comp(A,1)", Judge: ja},
		{ID: ids[17], Expr: "param_x0_comp(A,2)", Judge: ja},
		{ID: ids[18], Expr: "param_x0_comp(A,3)", Judge: ja},
		{ID: ids[19], Expr: "param_nb_comp(A,1)", Judge: jn},
		{ID: ids[20], Expr: "param_nb_comp(A,2)", Judge: jn},
		{ID: ids[21], Expr: "param_nb_comp(A,3)", Judge: jn},
	}
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`已知线性方程组 $${{system_title}}$$，则 $\lambda$={{blank:%s}}、$\mu$={{blank:%s}} 时方程组有无穷多解；此时系数矩阵的秩为 {{blank:%s}}，增广矩阵的秩为 {{blank:%s}}；增广阵行最简形（按行）{{blank:%s}} {{blank:%s}} {{blank:%s}} {{blank:%s}} {{blank:%s}} {{blank:%s}} {{blank:%s}} {{blank:%s}} {{blank:%s}} {{blank:%s}} {{blank:%s}} {{blank:%s}}；通解为 $x={{blank:%s}} {{blank:%s}} {{blank:%s}} + k\,{{blank:%s}} {{blank:%s}} {{blank:%s}}$`,
			ids[0], ids[1], ids[2], ids[3],
			ids[4], ids[5], ids[6], ids[7], ids[8], ids[9], ids[10], ids[11], ids[12], ids[13], ids[14], ids[15],
			ids[16], ids[17], ids[18], ids[19], ids[20], ids[21]),
		Variables: map[string]dsl.Variable{
			"A": {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{
				"rule":      "param_infinit_solution",
				"entry_min": -5, "entry_max": 5,
				"lambda_min": -10, "lambda_max": 10,
			}},
		},
		Derived: map[string]string{
			"system_title": "param_system_title(A)",
			"b3":           "_param_b",
		},
		Render: map[string]string{"system_title": "system_title"},
		Answer: dsl.AnswerSchema{FieldDefs: fds},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 线性方程组 $Ax=b$ 有无穷多解的充要条件是 $\mathrm{rank}(A)=\mathrm{rank}(A|b)<n$（未知数个数）。先取参数 $\lambda$ 使 $\det(A)=0$（系数矩阵降秩），再确定 $\mu$ 使增广矩阵秩不变，然后对增广矩阵做行变换求通解。

**步骤 1：** 由方程组 $Ax=b$（具体形式见题面），计算 $\det(A)$ 并令其为 0，求得使系数矩阵降秩的参数值 $\lambda={{expr:param_lambda_val(A)}}$。

**步骤 2：** 将 $\lambda={{expr:param_lambda_val(A)}}$ 代入方程组，确定常数项中参数 $\mu={{expr:param_mu_val(A)}}$ 使得 $\mathrm{rank}(A|b)=\mathrm{rank}(A)$，此时方程组有无穷多解。

**步骤 3：** 此时系数矩阵的秩 $\mathrm{rank}(A)={{expr:param_rank_A(A)}}$，增广矩阵的秩 $\mathrm{rank}(A|b)={{expr:param_rank_aug(A)}}$，二者相等且小于未知数个数 3，确认有无穷多解。

**步骤 4：** 对增广矩阵 $(A|b)$（3 行 × 4 列，含常数项列）做初等行变换化为行最简形（RREF），得到 12 个元素，按行依次填写：

第一行（第 1–4 个 RREF 元素）：
- $r_{11} = {{expr:param_rref_comp(A,1,1)}}$
- $r_{12} = {{expr:param_rref_comp(A,1,2)}}$
- $r_{13} = {{expr:param_rref_comp(A,1,3)}}$
- $r_{14} = {{expr:param_rref_comp(A,1,4)}}$

第二行（第 5–8 个 RREF 元素）：
- $r_{21} = {{expr:param_rref_comp(A,2,1)}}$
- $r_{22} = {{expr:param_rref_comp(A,2,2)}}$
- $r_{23} = {{expr:param_rref_comp(A,2,3)}}$
- $r_{24} = {{expr:param_rref_comp(A,2,4)}}$

第三行（第 9–12 个 RREF 元素）：
- $r_{31} = {{expr:param_rref_comp(A,3,1)}}$
- $r_{32} = {{expr:param_rref_comp(A,3,2)}}$
- $r_{33} = {{expr:param_rref_comp(A,3,3)}}$
- $r_{34} = {{expr:param_rref_comp(A,3,4)}}$

**步骤 5：** 从行最简形读出特解 $\eta$（3 维）和齐次基础解系向量 $\xi$（3 维）：

特解 $\eta$（第 17–19 空）：
- $\eta_1 = {{expr:param_x0_comp(A,1)}}$
- $\eta_2 = {{expr:param_x0_comp(A,2)}}$
- $\eta_3 = {{expr:param_x0_comp(A,3)}}$

基础解系向量 $\xi$（第 20–22 空）：
- $\xi_1 = {{expr:param_nb_comp(A,1)}}$
- $\xi_2 = {{expr:param_nb_comp(A,2)}}$
- $\xi_3 = {{expr:param_nb_comp(A,3)}}$

**步骤 6：** 通解为 $x=\eta+k\xi$，即：
$$x = \begin{pmatrix} {{expr:param_x0_comp(A,1)}} \\ {{expr:param_x0_comp(A,2)}} \\ {{expr:param_x0_comp(A,3)}} \end{pmatrix} + k \begin{pmatrix} {{expr:param_nb_comp(A,1)}} \\ {{expr:param_nb_comp(A,2)}} \\ {{expr:param_nb_comp(A,3)}} \end{pmatrix}$$`,
		},
	}
}
