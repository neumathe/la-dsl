package bank

import (
	"fmt"

	"github.com/neumathe/la-dsl/dsl"
)

// ──────────────────────────────────────────────────────────────
// Chapter 7 — 线性空间与线性变换（12 题）
// ──────────────────────────────────────────────────────────────

func buildChapter7_7() dsl.Problem {
	k := "Chapter7_7"
	ids := BlankIDs(k, 4)
	jw := &dsl.AnswerJudgeSpec{Kind: "rational_line", LineGroup: "w"}
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`与向量 $\alpha_1={{a1}},\alpha_2={{a2}},\alpha_3={{a3}}$ 都正交的非零向量是 $\lambda=$（填 4 个分量，允许整体乘以非零常数）：%s`,
			joinBlankPlaceholders(ids)),
		Variables: map[string]dsl.Variable{
			// 与原题一致：方程组 V^T w=0 的系数矩阵消元过程全是整数（V^T=L·[E|c]，det L=1）。
			"MT": {Kind: "matrix", Rows: 3, Cols: 4, Generator: map[string]interface{}{"rule": "ch7_rank_lu", "rank": 3, "l_max": 3, "c_min": -4, "c_max": 4, "entry_max": 30}},
		},
		Derived: map[string]string{
			"V":  "transpose(MT)",
			"a1": "col(V,1)", "a2": "col(V,2)", "a3": "col(V,3)",
			"R": "ch7_rref(MT)",
			"w": "nullvec(MT)",
		},
		Render: map[string]string{"a1": "a1", "a2": "a2", "a3": "a3"},
		Answer: dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{
			{ID: ids[0], Expr: "w[1]", Judge: jw},
			{ID: ids[1], Expr: "w[2]", Judge: jw},
			{ID: ids[2], Expr: "w[3]", Judge: jw},
			{ID: ids[3], Expr: "w[4]", Judge: jw},
		}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** $\lambda$ 与 $\alpha_1,\alpha_2,\alpha_3$ 都正交，等价于 $\alpha_i^T\lambda=0$，即齐次方程组 $V^T\lambda=0$，其中 $V^T$ 的各行就是 $\alpha_1^T,\alpha_2^T,\alpha_3^T$。把系数矩阵化为行最简形即可读出基础解系。

**步骤 1：** 系数矩阵 $V^T={{expr:MT}}$。

**步骤 2：** 行变换化为行最简形（本题行最简形各元素均为整数）：${{expr:R}}$。

**步骤 3：** 前三列为主元列，$x_4$ 为自由变量。令 $x_4=1$，由行最简形第 4 列得
$x_1=-({{expr:mget(R,1,4)}}),\ x_2=-({{expr:mget(R,2,4)}}),\ x_3=-({{expr:mget(R,3,4)}})$。

**步骤 4：** 验证：$\lambda$ 与每个 $\alpha_i$ 的内积均为 0。

**答案：** $\lambda=({{expr:w[1]}},{{expr:w[2]}},{{expr:w[3]}},{{expr:w[4]}})^T$（或其任意非零倍数）。`,
		},
	}
}

func buildChapter7_4() dsl.Problem {
	k := "Chapter7_4"
	ids := BlankIDs(k, 3)
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`向量空间 $\mathbb{R}^3$ 中向量 $\alpha={{a}}$ 在基 $\alpha_1={{b1}},\alpha_2={{b2}},\alpha_3={{b3}}$ 下的坐标为：%s`,
			joinBlankPlaceholders(ids)),
		Variables: map[string]dsl.Variable{
			// 与原题一致：基矩阵非三角但 det=1，先定整数坐标 x 再算 α=Bx。
			"B": {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{"rule": "ch7_unimodular", "max": 4}},
			"x": {Kind: "vector", Size: 3, Generator: map[string]interface{}{"rule": "range", "min": -5, "max": 5}},
		},
		Derived: map[string]string{
			"a":  "integer_solution(B,x)",
			"b1": "col(B,1)", "b2": "col(B,2)", "b3": "col(B,3)",
			"Bi": "inv(B)",
		},
		Render: map[string]string{"a": "a", "b1": "b1", "b2": "b2", "b3": "b3"},
		Answer: dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{
			{ID: ids[0], Expr: "x[1]"}, {ID: ids[1], Expr: "x[2]"}, {ID: ids[2], Expr: "x[3]"},
		}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 设坐标为 $x=(x_1,x_2,x_3)^T$，则 $x_1\alpha_1+x_2\alpha_2+x_3\alpha_3=\alpha$，即 $Bx=\alpha$，其中 $B=(\alpha_1,\alpha_2,\alpha_3)$。本题 $|B|={{expr:det(B)}}$，所以 $B^{-1}$ 是整数矩阵，对增广矩阵 $(B\mid\alpha)$ 做行变换时只出现整数，坐标也是整数。

**步骤 1：** $B={{expr:B}}$，$\alpha={{expr:a}}$。

**步骤 2：** 对 $(B\mid\alpha)$ 做初等行变换化为 $(E\mid x)$（等价于求 $B^{-1}={{expr:Bi}}$ 后计算 $x=B^{-1}\alpha$）。

**步骤 3：** 得 $x_1={{expr:x[1]}},\ x_2={{expr:x[2]}},\ x_3={{expr:x[3]}}$。验证：$({{expr:x[1]}})\alpha_1+({{expr:x[2]}})\alpha_2+({{expr:x[3]}})\alpha_3=\alpha$。

**答案：** $({{expr:x[1]}},{{expr:x[2]}},{{expr:x[3]}})^T$。`,
		},
	}
}

func buildChapter7_10() dsl.Problem {
	k := "Chapter7_10"
	ids := BlankIDs(k, 12)
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`向量空间 $\mathbb{R}[x]_3$ 中，由基 $1,x,x^2$ 到基 $\beta_1={{b1}},\beta_2={{b2}},\beta_3={{b3}}$ 的过渡矩阵为（第一行：{{blank:%s}} {{blank:%s}} {{blank:%s}}；第二行：{{blank:%s}} {{blank:%s}} {{blank:%s}}；第三行：{{blank:%s}} {{blank:%s}} {{blank:%s}}），$p(x)={{px}}$ 在基 $\beta_1,\beta_2,\beta_3$ 下的坐标为（{{blank:%s}} {{blank:%s}} {{blank:%s}}）`,
			ids[0], ids[1], ids[2], ids[3], ids[4], ids[5], ids[6], ids[7], ids[8], ids[9], ids[10], ids[11]),
		Variables: map[string]dsl.Variable{
			// 与原题一致：β_j 的次数依次为 0,1,2，过渡矩阵是上三角；先定整数坐标 y 再算 p(x)。
			"B": {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{"rule": "ch7_upper_tri", "diag_set": []interface{}{-2, -1, 1, 2}, "off_min": -2, "off_max": 2}},
			"y": {Kind: "vector", Size: 3, Generator: map[string]interface{}{"rule": "range", "min": -3, "max": 3}},
		},
		Derived: map[string]string{
			"p":  "integer_solution(B,y)",
			"b1": "poly_from_matcol(B,1)",
			"b2": "poly_from_matcol(B,2)",
			"b3": "poly_from_matcol(B,3)",
			"px": "poly_from_vec(p)",
		},
		Render: map[string]string{"px": "px", "b1": "b1", "b2": "b2", "b3": "b3"},
		Answer: dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{
			{ID: ids[0], Expr: "mget(B,1,1)"}, {ID: ids[1], Expr: "mget(B,1,2)"}, {ID: ids[2], Expr: "mget(B,1,3)"},
			{ID: ids[3], Expr: "mget(B,2,1)"}, {ID: ids[4], Expr: "mget(B,2,2)"}, {ID: ids[5], Expr: "mget(B,2,3)"},
			{ID: ids[6], Expr: "mget(B,3,1)"}, {ID: ids[7], Expr: "mget(B,3,2)"}, {ID: ids[8], Expr: "mget(B,3,3)"},
			{ID: ids[9], Expr: "y[1]"}, {ID: ids[10], Expr: "y[2]"}, {ID: ids[11], Expr: "y[3]"},
		}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 过渡矩阵 $P$ 满足 $(\beta_1,\beta_2,\beta_3)=(1,x,x^2)P$，第 $j$ 列就是 $\beta_j$ 的系数（按 $1,x,x^2$ 排列）。$\beta_1,\beta_2,\beta_3$ 的次数依次为 0、1、2，所以 $P$ 是上三角矩阵。$p(x)$ 在新基下的坐标 $y$ 满足 $Py=p$（$p$ 为 $p(x)$ 的系数列），从最后一个方程回代即可。

**步骤 1：** 读出各 $\beta_j$ 的系数，得 $P={{expr:B}}$。

**步骤 2：** $p(x)={{expr:poly_from_vec(p)}}$ 的系数列为 $p={{expr:p}}$，解 $Py=p$。

**步骤 3：** 回代：$y_3=\dfrac{ {{expr:p[3]}} }{ {{expr:mget(B,3,3)}} }={{expr:y[3]}}$；
$y_2=\dfrac{({{expr:p[2]}})-({{expr:mget(B,2,3)}})y_3}{ {{expr:mget(B,2,2)}} }={{expr:y[2]}}$；
$y_1=\dfrac{({{expr:p[1]}})-({{expr:mget(B,1,2)}})y_2-({{expr:mget(B,1,3)}})y_3}{ {{expr:mget(B,1,1)}} }={{expr:y[1]}}$。

**步骤 4：** 验证：$({{expr:y[1]}})\beta_1+({{expr:y[2]}})\beta_2+({{expr:y[3]}})\beta_3=p(x)$。

**答案：** $P={{expr:B}}$，坐标 $({{expr:y[1]}},{{expr:y[2]}},{{expr:y[3]}})^T$。`,
		},
	}
}

func buildChapter7_9() dsl.Problem {
	k := "Chapter7_9"
	ids := BlankIDs(k, 9)
	fds := make([]dsl.AnswerFieldDef, 0, 9)
	for i := 1; i <= 3; i++ {
		for j := 1; j <= 3; j++ {
			fds = append(fds, dsl.AnswerFieldDef{
				ID:     ids[(i-1)*3+j-1],
				Expr:   fmt.Sprintf("mget(Tnew,%d,%d)", i, j),
				Layout: dsl.LayoutMatrixCell("P^{-1}AP", i, j, 3, 3, "P^{-1}AP"),
			})
		}
	}
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`设线性空间 $\mathbb{R}[x]_3$ 上线性变换 $T$ 在基 $\varepsilon_1,\varepsilon_2,\varepsilon_3$ 下的矩阵为 $A={{A}}$，求 $T$ 在基 ${{basis_text}}$ 下的矩阵：%s`,
			joinBlankPlaceholders(ids)),
		Variables: map[string]dsl.Variable{
			"A": {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{"rule": "range", "min": -3, "max": 3}},
			// 与原题一致：P=E_{12}(a)E_{23}(b)，p13=p12·p23，P^{-1} 稀疏。
			"P": {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{"rule": "ch7_upper_unit_factored", "min": -3, "max": 3}},
		},
		Derived: map[string]string{
			"basis_text": "basis_linear_combo_title(P)",
			"0Pi":        "inv(P)",
			"0PiA":       "matmul(0Pi, A)",
			"Tnew":       "matmul(0PiA, P)",
		},
		Render: map[string]string{"A": "A", "basis_text": "basis_text"},
		Answer: dsl.AnswerSchema{FieldDefs: fds},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 由新基的表达式写出过渡矩阵 $P$（第 $j$ 列是第 $j$ 个新基向量在 $\varepsilon_1,\varepsilon_2,\varepsilon_3$ 下的系数），则 $T$ 在新基下的矩阵为 $P^{-1}AP$。本题 $P$ 的 $(1,3)$ 元恰好等于 $(1,2)$ 元与 $(2,3)$ 元之积，即 $P=E_{12}(a)E_{23}(b)$ 是两个初等矩阵之积，于是 $P^{-1}=E_{23}(-b)E_{12}(-a)$ 只需把这两个元素变号、$(1,3)$ 元为 0，不必用伴随矩阵求逆。

**步骤 1：** 过渡矩阵 $P={{expr:P}}$，其中 $a={{expr:mget(P,1,2)}}$，$b={{expr:mget(P,2,3)}}$，$ab={{expr:mget(P,1,3)}}$。

**步骤 2：** $P^{-1}={{expr:0Pi}}$。

**步骤 3：** $P^{-1}A={{expr:0PiA}}$。

**步骤 4：** $P^{-1}AP={{expr:Tnew}}$。

**步骤 5：** 检验：$\operatorname{tr}(P^{-1}AP)=\operatorname{tr}A={{expr:ch7_trace(A)}}$ 。

**答案：** $P^{-1}AP={{expr:Tnew}}$。`,
		},
	}
}

func buildChapter7_1() dsl.Problem {
	k := "Chapter7_1"
	id := BlankIDs(k, 1)[0]
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title:   fmt.Sprintf(`设 $V=\left\{\begin{bmatrix}0&-x\\-2y&-2x-y+1\end{bmatrix}\mid x,y\in\mathbb{R}\right\}$，判断 $V$ 是否构成 $\mathbb{R}$ 上的线性空间（1=是，0=否）：{{blank:%s}}`, id),
		Variables: map[string]dsl.Variable{
			"s": {Kind: "scalar", Fixed: 0},
		},
		Answer: dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{{ID: id, Expr: "s"}}},
		Meta: map[string]interface{}{
			"solution_zh": `解题步骤：

第一步：回顾线性空间的定义。一个集合 V 构成 R 上的线性空间，必须满足若干公理，其中最基本的要求是：V 必须包含零向量（零元）。对于 2×2 矩阵空间，零向量即零矩阵 O = [[0,0],[0,0]]。

第二步：检查零矩阵是否在 V 中。V 中矩阵的一般形式为 [[0, -x], [-2y, -2x-y+1]]。若此矩阵等于零矩阵，则各位置元素须满足：
  左上角：0 = 0（恒成立）
  右上角：-x = 0 → x = 0
  左下角：-2y = 0 → y = 0
  右下角：-2x - y + 1 = 0

第三步：将 x = 0, y = 0 代入右下角：-2(0) - 0 + 1 = 1 ≠ 0。矛盾！

第四步：因此，不存在任何 x, y ∈ R 使得 V 中的矩阵等于零矩阵。V 不包含零元。

第五步：V 中的元素当 x = 0, y = 0 时为 [[0, 0], [0, 1]]，这并非零矩阵。零矩阵 [[0,0],[0,0]] 不在 V 中。

结论：V 不包含零元，因此 V 不构成 R 上的线性空间。

答案：{{expr:s}}（即 0 = 否）`,
		},
	}
}

func buildChapter7_2() dsl.Problem {
	k := "Chapter7_2"
	ids := BlankIDs(k, 5)
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`线性空间 $V=\{ax^1+bx^3+cx^4 \mid a,b,c\in \mathbb{R}\}$ 的维数是 {{blank:%s}}，一组基可以取为 $x^{{blank:%s}}, x^{{blank:%s}}, x^{{blank:%s}}, x^{{blank:%s}}$（从左至右依次填写，多余的空填 0）`,
			ids[0], ids[1], ids[2], ids[3], ids[4]),
		Variables: map[string]dsl.Variable{
			"dim": {Kind: "scalar", Fixed: 3},
			"e1":  {Kind: "scalar", Fixed: 1},
			"e2":  {Kind: "scalar", Fixed: 3},
			"e3":  {Kind: "scalar", Fixed: 4},
			"e4":  {Kind: "scalar", Fixed: 0},
		},
		Answer: dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{
			{ID: ids[0], Expr: "dim"},
			{ID: ids[1], Expr: "e1"},
			{ID: ids[2], Expr: "e2"},
			{ID: ids[3], Expr: "e3"},
			{ID: ids[4], Expr: "e4"},
		}},
		Meta: map[string]interface{}{
			"solution_zh": `解题步骤：

第一步：分析空间 V 的结构。V = {ax¹ + bx³ + cx⁴ | a, b, c ∈ R}，即 V 中的每个元素都是 x¹, x³, x⁴ 这三个单项式的线性组合，系数 a, b, c 可以取任意实数。

第二步：判断生成元。V 由 {x¹, x³, x⁴} 生成，即 V = L(x¹, x³, x⁴)。这三个多项式张成整个空间 V。

第三步：验证线性无关性。设 k₁·x¹ + k₂·x³ + k₃·x⁴ = 0（零多项式）。零多项式的所有系数均为 0，即：
  x¹ 的系数：k₁ = 0
  x³ 的系数：k₂ = 0
  x⁴ 的系数：k₃ = 0
只有零解 k₁ = k₂ = k₃ = 0，因此 {x¹, x³, x⁴} 线性无关。

第四步：{x¹, x³, x⁴} 既是 V 的生成元组，又线性无关，所以它是 V 的一组基。基中含有 {{expr:dim}} = 3 个向量，故 dim(V) = {{expr:dim}}。

第五步：为什么 x² 不在 V 中？因为 V 的定义中只包含 x¹, x³, x⁴ 的线性组合，x² 的系数始终为 0，无法通过调整 a, b, c 得到 x² 项。即对任意 a, b, c ∈ R，ax¹ + bx³ + cx⁴ 中 x² 的系数恒为 0。

第六步：题目要求填写 4 个基向量指数，基只有 3 个元素 {x¹, x³, x⁴}，多余的最后一个空填 {{expr:e4}} = 0。

答案：维数 = {{expr:dim}}，基为 x^{{expr:e1}}, x^{{expr:e2}}, x^{{expr:e3}}，多余空填 {{expr:e4}}。`,
		},
	}
}

// Ch7_3: R^{2×2} 中矩阵在给定基下的坐标（同构于 R⁴）
func buildChapter7_3() dsl.Problem {
	k := "Chapter7_3"
	ids := BlankIDs(k, 4)
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`线性空间 $\mathbb{R}^{2\times2}$ 中元素 $A={{MA}}$ 在基 $B_1={{M1}},B_2={{M2}},B_3={{M3}},B_4={{M4}}$ 下的坐标为：%s`,
			joinBlankPlaceholders(ids)),
		Variables: map[string]dsl.Variable{
			// 与原题一致：按行拉直后基矩阵为上三角（对角元非零），先定整数坐标 x 再算 A。
			"B": {Kind: "matrix", Rows: 4, Cols: 4, Generator: map[string]interface{}{"rule": "ch7_upper_tri", "diag_set": []interface{}{-4, -3, -2, -1, 1, 2, 3, 4}, "off_min": -2, "off_max": 2}},
			"x": {Kind: "vector", Size: 4, Generator: map[string]interface{}{"rule": "range", "min": -5, "max": 5}},
		},
		Derived: map[string]string{
			"a":  "integer_solution(B,x)",
			"MA": "ch7_mat22_vec(a)",
			"M1": "ch7_mat22_col(B,1)", "M2": "ch7_mat22_col(B,2)", "M3": "ch7_mat22_col(B,3)", "M4": "ch7_mat22_col(B,4)",
		},
		Render: map[string]string{"MA": "MA", "M1": "M1", "M2": "M2", "M3": "M3", "M4": "M4"},
		Answer: dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{
			{ID: ids[0], Expr: "x[1]"},
			{ID: ids[1], Expr: "x[2]"},
			{ID: ids[2], Expr: "x[3]"},
			{ID: ids[3], Expr: "x[4]"},
		}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 把 $2\times2$ 矩阵 $\begin{bmatrix}a&b\\c&d\end{bmatrix}$ 按行拉直成 $(a,b,c,d)^T$，$\mathbb{R}^{2\times2}$ 就化为 $\mathbb{R}^4$。设坐标为 $x$，则 $x_1B_1+x_2B_2+x_3B_3+x_4B_4=A$ 化为 $Bx=\alpha$。本题的基矩阵 $B$ 是上三角矩阵，从最后一个方程开始回代即可。

**步骤 1：** 拉直后 $B=(B_1,B_2,B_3,B_4)={{expr:B}}$，$\alpha={{expr:a}}$。

**步骤 2：** 由第 4 个方程：$x_4=\dfrac{ {{expr:a[4]}} }{ {{expr:mget(B,4,4)}} }={{expr:x[4]}}$。

**步骤 3：** 由第 3 个方程：$x_3=\dfrac{({{expr:a[3]}})-({{expr:mget(B,3,4)}})x_4}{ {{expr:mget(B,3,3)}} }={{expr:x[3]}}$。

**步骤 4：** 由第 2 个方程：$x_2=\dfrac{({{expr:a[2]}})-({{expr:mget(B,2,3)}})x_3-({{expr:mget(B,2,4)}})x_4}{ {{expr:mget(B,2,2)}} }={{expr:x[2]}}$。

**步骤 5：** 由第 1 个方程：$x_1=\dfrac{({{expr:a[1]}})-({{expr:mget(B,1,2)}})x_2-({{expr:mget(B,1,3)}})x_3-({{expr:mget(B,1,4)}})x_4}{ {{expr:mget(B,1,1)}} }={{expr:x[1]}}$。

**答案：** $({{expr:x[1]}},{{expr:x[2]}},{{expr:x[3]}},{{expr:x[4]}})^T$。`,
		},
	}
}

func buildChapter7_5_1() dsl.Problem { return buildCh7SpanBasis("Chapter7_5_1", 2) }

func buildChapter7_5_2() dsl.Problem { return buildCh7SpanBasis("Chapter7_5_2", 3) }

func buildChapter7_5_3() dsl.Problem {
	k := "Chapter7_5_3"
	ids := BlankIDs(k, 5)
	// 任一组极大线性无关列均判对。
	jb := &dsl.AnswerJudgeSpec{Kind: "sorted_basis_columns", BasisGroup: "basis", MatrixVar: "A", Ncols: 4}
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`设 $\alpha_1,\alpha_2,\alpha_3,\alpha_4$ 为矩阵 $A={{A}}$ 的四列，向量空间 $L(\alpha_1,\alpha_2,\alpha_3,\alpha_4)$ 的维数是 {{blank:%s}}，一组基可取为 $\alpha_{{blank:%s}}, \alpha_{{blank:%s}}, \alpha_{{blank:%s}}, \alpha_{{blank:%s}}$（多余的空填 0）`,
			ids[0], ids[1], ids[2], ids[3], ids[4]),
		Variables: map[string]dsl.Variable{
			"A": {Kind: "matrix", Rows: 4, Cols: 4, Generator: map[string]interface{}{"rule": "range", "min": -4, "max": 4}},
		},
		Render: map[string]string{"A": "A"},
		Answer: dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{
			{ID: ids[0], Expr: "space_rank(A)"},
			{ID: ids[1], Expr: "basis_index(A,1)", Judge: jb},
			{ID: ids[2], Expr: "basis_index(A,2)", Judge: jb},
			{ID: ids[3], Expr: "basis_index(A,3)", Judge: jb},
			{ID: ids[4], Expr: "basis_index(A,4)", Judge: jb},
		}},
		Meta: map[string]interface{}{
			"solution_zh": `解题步骤：

第一步：矩阵 A 的四个列向量为：
  α₁ = ({{expr:mget(A,1,1)}}, {{expr:mget(A,2,1)}}, {{expr:mget(A,3,1)}}, {{expr:mget(A,4,1)}})^T
  α₂ = ({{expr:mget(A,1,2)}}, {{expr:mget(A,2,2)}}, {{expr:mget(A,3,2)}}, {{expr:mget(A,4,2)}})^T
  α₃ = ({{expr:mget(A,1,3)}}, {{expr:mget(A,2,3)}}, {{expr:mget(A,3,3)}}, {{expr:mget(A,4,3)}})^T
  α₄ = ({{expr:mget(A,1,4)}}, {{expr:mget(A,2,4)}}, {{expr:mget(A,3,4)}}, {{expr:mget(A,4,4)}})^T

向量空间 L(α₁, α₂, α₃, α₄) 的维数等于 A 的列秩。

第二步：对 A 作行初等变换化为行最简形（RREF）。行初等变换不改变列向量之间的线性关系。

第三步：RREF 中主元的个数即为 A 的秩 r = {{expr:space_rank(A)}}，这也是向量空间的维数。

第四步：RREF 中主元所在列号给出原矩阵 A 中极大线性无关组的列下标：
  第 1 个基向量：α_{{expr:basis_index(A,1)}}
  第 2 个基向量：α_{{expr:basis_index(A,2)}}
  第 3 个基向量：α_{{expr:basis_index(A,3)}}
  第 4 个基向量：α_{{expr:basis_index(A,4)}}（若秩 < 4 则填 0）

答案：维数 = {{expr:space_rank(A)}}，基下标依次为 α_{{expr:basis_index(A,1)}}, α_{{expr:basis_index(A,2)}}, α_{{expr:basis_index(A,3)}}, α_{{expr:basis_index(A,4)}}（不足填 0）`,
		},
	}
}

// Ch7_6: 在内积 (f,g)=∫₋₁¹ f·g dx 下对三个多项式做 Schmidt 正交化，
// 填写 g₁,g₂,g₃ 各系数（常数项、x系数、x²系数，共 9 空）。
func buildChapter7_6() dsl.Problem {
	k := "Chapter7_6"
	ids := BlankIDs(k, 9)
	fds := make([]dsl.AnswerFieldDef, 0, 9)
	for j := 1; j <= 3; j++ {
		jg := &dsl.AnswerJudgeSpec{Kind: "rational_line", LineGroup: fmt.Sprintf("g%d", j)}
		for c := 1; c <= 3; c++ {
			fds = append(fds, dsl.AnswerFieldDef{
				ID:    ids[(j-1)*3+c-1],
				Expr:  fmt.Sprintf("poly_schmidt_comp(P,%d,%d)", j, c),
				Judge: jg,
			})
		}
	}
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`在内积 $\langle f,g\rangle=\int_{-1}^{1}f(x)g(x)\,dx$ 下，对 {{input_text}} 做 Schmidt 正交化，依次填 $g_1,g_2,g_3$ 各系数（常数项、$x$ 系数、$x^2$ 系数；答案可能含分数，请填写 a/b 格式；每个多项式允许整体乘以非零数不影响判分）：%s`,
			joinBlankPlaceholders(ids)),
		Variables: map[string]dsl.Variable{
			"P": {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{"rule": "poly_schmidt_integral", "coef_min": -5, "coef_max": 5}},
		},
		Derived: map[string]string{
			"input_text": "poly_schmidt_input_text(P)",
		},
		Render: map[string]string{"input_text": "input_text"},
		Answer: dsl.AnswerSchema{FieldDefs: fds},
		Meta: map[string]interface{}{
			"solution_zh": `解题步骤：

第一步：输入的三个多项式为 {{input_text}}。即
  f₁(x) 的系数向量 = ({{expr:mget(P,1,1)}}, {{expr:mget(P,2,1)}}, {{expr:mget(P,3,1)}})^T，f₁(x) = {{expr:poly_from_matcol(P,1)}}
  f₂(x) 的系数向量 = ({{expr:mget(P,1,2)}}, {{expr:mget(P,2,2)}}, {{expr:mget(P,3,2)}})^T，f₂(x) = {{expr:poly_from_matcol(P,2)}}
  f₃(x) 的系数向量 = ({{expr:mget(P,1,3)}}, {{expr:mget(P,2,3)}}, {{expr:mget(P,3,3)}})^T，f₃(x) = {{expr:poly_from_matcol(P,3)}}
其中系数向量的三个分量分别对应常数项、x 系数、x² 系数。

第二步：在内积 ⟨f,g⟩ = ∫₋₁¹ f(x)g(x)dx 下，基本内积值（利用奇偶性简化计算）：
  ⟨1, 1⟩ = ∫₋₁¹ 1 dx = 2
  ⟨1, x⟩ = ∫₋₁¹ x dx = 0（奇函数在对称区间上积分为 0）
  ⟨1, x²⟩ = ∫₋₁¹ x² dx = 2/3
  ⟨x, x⟩ = ∫₋₁¹ x² dx = 2/3
  ⟨x, x²⟩ = ∫₋₁¹ x³ dx = 0（奇函数）
  ⟨x², x²⟩ = ∫₋₁¹ x⁴ dx = 2/5

对于任意两个多项式 f(x) = a₀ + a₁x + a₂x² 和 g(x) = b₀ + b₁x + b₂x²，有：
  ⟨f, g⟩ = a₀b₀·2 + (a₀b₂ + a₂b₀)·(2/3) + a₁b₁·(2/3) + a₂b₂·(2/5)

第三步：g₁ = f₁ = {{expr:poly_from_matcol(P,1)}}
  g₁ 的系数：常数项 = {{expr:poly_schmidt_comp(P,1,1)}}，x 系数 = {{expr:poly_schmidt_comp(P,1,2)}}，x² 系数 = {{expr:poly_schmidt_comp(P,1,3)}}

第四步：g₂ = f₂ − (⟨f₂, g₁⟩/⟨g₁, g₁⟩) · g₁
  计算 ⟨f₂, g₁⟩ 和 ⟨g₁, g₁⟩（利用第二步的基本内积公式逐项展开）
  投影系数 c₂₁ = ⟨f₂, g₁⟩/⟨g₁, g₁⟩
  g₂ = f₂ − c₂₁ · g₁

  g₂ 的系数：常数项 = {{expr:poly_schmidt_comp(P,2,1)}}，x 系数 = {{expr:poly_schmidt_comp(P,2,2)}}，x² 系数 = {{expr:poly_schmidt_comp(P,2,3)}}

第五步：g₃ = f₃ − (⟨f₃, g₁⟩/⟨g₁, g₁⟩) · g₁ − (⟨f₃, g₂⟩/⟨g₂, g₂⟩) · g₂
  计算 ⟨f₃, g₁⟩, ⟨f₃, g₂⟩, ⟨g₂, g₂⟩
  投影系数 c₃₁ = ⟨f₃, g₁⟩/⟨g₁, g₁⟩，c₃₂ = ⟨f₃, g₂⟩/⟨g₂, g₂⟩
  g₃ = f₃ − c₃₁ · g₁ − c₃₂ · g₂

  g₃ 的系数：常数项 = {{expr:poly_schmidt_comp(P,3,1)}}，x 系数 = {{expr:poly_schmidt_comp(P,3,2)}}，x² 系数 = {{expr:poly_schmidt_comp(P,3,3)}}

第六步：验证正交性：⟨gᵢ, gⱼ⟩ = 0（i ≠ j）。利用第二步的内积公式，将 gᵢ, gⱼ 的系数代入逐项计算，结果应为 0。

答案：g₁ 系数 = ({{expr:poly_schmidt_comp(P,1,1)}}, {{expr:poly_schmidt_comp(P,1,2)}}, {{expr:poly_schmidt_comp(P,1,3)}})
      g₂ 系数 = ({{expr:poly_schmidt_comp(P,2,1)}}, {{expr:poly_schmidt_comp(P,2,2)}}, {{expr:poly_schmidt_comp(P,2,3)}})
      g₃ 系数 = ({{expr:poly_schmidt_comp(P,3,1)}}, {{expr:poly_schmidt_comp(P,3,2)}}, {{expr:poly_schmidt_comp(P,3,3)}})`,
		},
	}
}

func buildChapter7_8() dsl.Problem {
	k := "Chapter7_8"
	ids := BlankIDs(k, 9)
	fds := make([]dsl.AnswerFieldDef, 0, 9)
	for i := 1; i <= 3; i++ {
		for j := 1; j <= 3; j++ {
			fds = append(fds, dsl.AnswerFieldDef{
				ID:     ids[(i-1)*3+j-1],
				Expr:   fmt.Sprintf("mget(Tnew,%d,%d)", i, j),
				Layout: dsl.LayoutMatrixCell("B^{-1}A_0B", i, j, 3, 3, "B^{-1}A_0B"),
			})
		}
	}
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`设线性空间 $\mathbb{R}^3$ 上线性变换 ${{T_formula}}$，在基 $\xi_1={{b1}},\xi_2={{b2}},\xi_3={{b3}}$ 下的矩阵为：%s`,
			joinBlankPlaceholders(ids)),
		Variables: map[string]dsl.Variable{
			"A0": {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{"rule": "range", "min": -3, "max": 3}},
			// 与原题一致：基矩阵非三角但 det=1，逆矩阵为整数矩阵。
			"B": {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{"rule": "ch7_unimodular", "max": 3}},
		},
		Derived: map[string]string{
			"T_formula": "linear_transform_title(A0)",
			"b1":        "col(B,1)",
			"b2":        "col(B,2)",
			"b3":        "col(B,3)",
			"0Bi":       "inv(B)",
			"0BiA0":     "matmul(0Bi, A0)",
			"Tnew":      "matmul(0BiA0, B)",
		},
		Render: map[string]string{"T_formula": "T_formula", "b1": "b1", "b2": "b2", "b3": "b3"},
		Answer: dsl.AnswerSchema{FieldDefs: fds},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** $T$ 在标准基 $e_1,e_2,e_3$ 下的矩阵 $A_0$ 可直接从 $T$ 的表达式读出（第 $i$ 行是第 $i$ 个分量的系数）。以 $\xi_1,\xi_2,\xi_3$ 为列得 $B$，则 $(\xi_1,\xi_2,\xi_3)=(e_1,e_2,e_3)B$，$T$ 在新基下的矩阵为 $B^{-1}A_0B$。本题 $|B|={{expr:det(B)}}$，$B^{-1}$ 是整数矩阵，计算全程不出现分数。

**步骤 1：** $A_0={{expr:A0}}$，$B={{expr:B}}$。

**步骤 2：** 求逆（可对 $(B\mid E)$ 做行变换）：$B^{-1}={{expr:0Bi}}$。

**步骤 3：** $B^{-1}A_0={{expr:0BiA0}}$。

**步骤 4：** $B^{-1}A_0B={{expr:Tnew}}$。

**步骤 5：** 检验：$\operatorname{tr}(B^{-1}A_0B)=\operatorname{tr}A_0={{expr:ch7_trace(A0)}}$。

**答案：** ${{expr:Tnew}}$。`,
		},
	}
}

// buildCh7SpanBasis 原题 7_5_1（秩 2）、7_5_2（秩 3）：四个 4 维向量中前 rank 个为极大无关组，
// 其余为它们的整系数组合（A=L·[E|C]，行最简形全为整数）。
func buildCh7SpanBasis(k string, rank int) dsl.Problem {
	ids := BlankIDs(k, 5)
	// 任一组极大线性无关列均判对。
	jb := &dsl.AnswerJudgeSpec{Kind: "sorted_basis_columns", BasisGroup: "basis", MatrixVar: "A", Ncols: 4}
	dep := ""
	for j := rank + 1; j <= 4; j++ {
		terms := ""
		for i := 1; i <= rank; i++ {
			if i > 1 {
				terms += "+"
			}
			terms += fmt.Sprintf(`({{expr:mget(R,%d,%d)}})\alpha_%d`, i, j, i)
		}
		dep += fmt.Sprintf("- $\\alpha_%d=%s$；\n", j, terms)
	}
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`由向量组 $\alpha_1={{a1}},\alpha_2={{a2}},\alpha_3={{a3}},\alpha_4={{a4}}$ 生成的向量空间 $L(\alpha_1,\alpha_2,\alpha_3,\alpha_4)$ 的维数是 {{blank:%s}}，一组基可取为 $\alpha_{{blank:%s}}, \alpha_{{blank:%s}}, \alpha_{{blank:%s}}, \alpha_{{blank:%s}}$（从左至右依次填写，多余的空填 0）`,
			ids[0], ids[1], ids[2], ids[3], ids[4]),
		Variables: map[string]dsl.Variable{
			// 与原题一致：存在相关列且行最简形为整数，考查“行变换不改变列的线性关系”。
			"A": {Kind: "matrix", Rows: 4, Cols: 4, Generator: map[string]interface{}{"rule": "ch7_rank_lu", "rank": rank, "l_max": 3, "c_min": -3, "c_max": 3, "entry_max": 30}},
		},
		Derived: map[string]string{
			"a1": "col(A,1)", "a2": "col(A,2)", "a3": "col(A,3)", "a4": "col(A,4)",
			"R": "ch7_rref(A)",
		},
		Render: map[string]string{"a1": "a1", "a2": "a2", "a3": "a3", "a4": "a4"},
		Answer: dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{
			{ID: ids[0], Expr: "space_rank(A)"},
			{ID: ids[1], Expr: "basis_index(A,1)", Judge: jb},
			{ID: ids[2], Expr: "basis_index(A,2)", Judge: jb},
			{ID: ids[3], Expr: "basis_index(A,3)", Judge: jb},
			{ID: ids[4], Expr: "basis_index(A,4)", Judge: jb},
		}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 以 $\alpha_1,\dots,\alpha_4$ 为列构成矩阵 $A$，只做初等**行**变换化为行最简形。行变换不改变列向量之间的线性关系，所以行最简形中主元所在的列，对应原向量组的一个极大无关组（即 $L$ 的一组基），主元个数就是维数；非主元列直接给出其余向量的表示系数。

**步骤 1：** $A=(\alpha_1,\alpha_2,\alpha_3,\alpha_4)={{expr:A}}$。

**步骤 2：** 行变换化为行最简形：$A\to {{expr:R}}$。

**步骤 3：** 主元在第 $1$ 至第 {{expr:space_rank(A)}} 列，故 $\dim L={{expr:space_rank(A)}}$，一组基为 $\alpha_{{expr:basis_index(A,1)}},\alpha_{{expr:basis_index(A,2)}},\ldots$（其余空填 0）。

**步骤 4：** 由非主元列读出其余向量的表示（可代回验证）：
` + dep + `
**答案：** 维数 {{expr:space_rank(A)}}；基的下标依次为 {{expr:basis_index(A,1)}}, {{expr:basis_index(A,2)}}, {{expr:basis_index(A,3)}}, {{expr:basis_index(A,4)}}。`,
		},
	}
}
