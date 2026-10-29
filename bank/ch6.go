package bank

import (
	"fmt"

	"github.com/neumathe/la-dsl/dsl"
)

func chapter6QuadraticMatrix10(key string, symExpr string, codeHint string) dsl.Problem {
	ids := BlankIDs(key, 10)
	fds := make([]dsl.AnswerFieldDef, 0, 10)
	k := 1
	for i := 1; i <= 3; i++ {
		for j := 1; j <= 3; j++ {
			fds = append(fds, dsl.AnswerFieldDef{
				ID:     ids[k-1],
				Expr:   fmt.Sprintf("mget(S,%d,%d)", i, j),
				Layout: dsl.LayoutMatrixCell("S", i, j, 3, 3, "S"),
			})
			k++
		}
	}
	fds = append(fds, dsl.AnswerFieldDef{ID: ids[9], Expr: symExpr})
	title := fmt.Sprintf(
		`设二次型 $f(x_1,x_2,x_3)={{expr}}$，写出对应的对称矩阵 $S$ 的 9 个元素（按行自上而下、从左到右），最后一空填写正定性代码（%s）：%s`,
		codeHint, joinBlankPlaceholders(ids))
	return dsl.Problem{
		ID:      ProblemID(key),
		Version: "bank-v1",
		Title:   title,
		Variables: map[string]dsl.Variable{
			// 与原题一致：S=LDLᵀ（L 单位下三角整数阵），顺序主子式/配方主元均为整数；正定、负定、不定各约 1/3。
			"S": {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{"rule": "ch56_ldl", "sign": "random", "l_min": -3, "l_max": 3, "d_max": 5}},
		},
		Derived: map[string]string{"expr": "quad_expr(S)", "code": symExpr},
		Render:  map[string]string{"expr": "expr"},
		Answer:  dsl.AnswerSchema{FieldDefs: fds},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 二次型的矩阵：$S_{ii}$ 为 $x_i^2$ 的系数，$S_{ij}=S_{ji}$ 为 $x_ix_j$ 系数的一半。正定性用顺序主子式判断：全大于 0 为正定；奇数阶为负、偶数阶为正（$\Delta_1<0,\Delta_2>0,\Delta_3<0$）为负定；否则（且 $|S|\neq0$）为不定。

**步骤 1：** 平方项系数给出主对角元：$S_{11}={{expr:mget(S,1,1)}}$，$S_{22}={{expr:mget(S,2,2)}}$，$S_{33}={{expr:mget(S,3,3)}}$；交叉项系数的一半给出 $S_{12}={{expr:mget(S,1,2)}}$，$S_{13}={{expr:mget(S,1,3)}}$，$S_{23}={{expr:mget(S,2,3)}}$。
$$S=\begin{pmatrix}{{expr:mget(S,1,1)}}&{{expr:mget(S,1,2)}}&{{expr:mget(S,1,3)}}\\{{expr:mget(S,2,1)}}&{{expr:mget(S,2,2)}}&{{expr:mget(S,2,3)}}\\{{expr:mget(S,3,1)}}&{{expr:mget(S,3,2)}}&{{expr:mget(S,3,3)}}\end{pmatrix}$$

**步骤 2：** 顺序主子式：
- $\Delta_1={{expr:ch56_meta(delta1)}}$；
- $\Delta_2=({{expr:mget(S,1,1)}})\times({{expr:mget(S,2,2)}})-({{expr:mget(S,1,2)}})^2={{expr:ch56_meta(delta2)}}$；
- $\Delta_3=|S|={{expr:det(S)}}$（先用第 1 行消去第 2、3 行的第 1 列再计算更快）。

也可以配方验证：$f={{expr:ch56_meta(d1)}}\,\bigl(x_1+({{expr:ch56_meta(l21)}})x_2+({{expr:ch56_meta(l31)}})x_3\bigr)^2+({{expr:ch56_meta(d2)}})\bigl(x_2+({{expr:ch56_meta(l32)}})x_3\bigr)^2+({{expr:ch56_meta(d3)}})x_3^2$，三个系数的符号决定正定性。

**步骤 3：** 按上述符号规律判断，并按题面编码填写正定性代码 {{code}}。`,
		},
	}
}

func buildChapter6_1_1() dsl.Problem {
	return chapter6QuadraticMatrix10("Chapter6_1_1", "symcode_611(S)", "正定填1，负定填0，不定填2")
}

func buildChapter6_1_2() dsl.Problem {
	return chapter6QuadraticMatrix10("Chapter6_1_2", "symcode_612(S)", "正定填1，负定填2，不定填0")
}

func buildChapter6_1_3() dsl.Problem {
	return chapter6QuadraticMatrix10("Chapter6_1_3", "symcode_612(S)", "正定填1，负定填2，不定填0")
}

// Ch6_2: 给定 3×3 对称阵 A 和对角阵 B，判断是否相似（0/1）和是否合同（0/1）。
// 相似 <=> 特征值相同；合同 <=> 惯性指数相同。
func buildChapter6_2() dsl.Problem {
	k := "Chapter6_2"
	ids := BlankIDs(k, 2)
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`设对称阵 $A={{A}}$ 与对角阵 $B={{B}}$，判断 A 与 B 是否相似及是否合同（是填1;否填0）：%s`,
			joinBlankPlaceholders(ids)),
		Variables: map[string]dsl.Variable{
			// 与原题一致：A 为非对角对称阵（特征值互异的小整数），B 为对角阵；比较迹/特征值与惯性指数。
			"A": {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{"rule": "ch56_sim_cong", "lambda_min": -6, "lambda_max": 6, "vec_max": 2, "max_entry": 15}},
		},
		Derived: map[string]string{
			"B":    "sc_diag_matrix(A)",
			"sim":  "is_similar(A)",
			"cong": "is_congruent(A)",
		},
		Render: map[string]string{"A": "A", "B": "B"},
		Answer: dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{
			{ID: ids[0], Expr: "sim"},
			{ID: ids[1], Expr: "cong"},
		}},
		Meta: map[string]interface{}{
			"bank_topic": "similarity_congruence",
			"solution_zh": `**解题思路：** 实对称矩阵都可对角化，所以 $A$ 与对角阵 $B$ 相似 $\Leftrightarrow$ 特征值（含重数）相同，一个快速的必要条件是 $\operatorname{tr}A=\operatorname{tr}B$；两个实对称矩阵合同 $\Leftrightarrow$ 正、负惯性指数相同（正、负特征值个数相同）。

**步骤 1（迹）：** $\operatorname{tr}A={{expr:ch56_meta(sc_trA)}}$，$\operatorname{tr}B={{expr:ch56_meta(sc_trB)}}$。若两者不等，可立即判定不相似。

**步骤 2（特征值）：** 解 $|\lambda E-A|=0$ 得 $A$ 的特征值为 ${{expr:ch56_meta(sc_lambdas)}}$；$B$ 的特征值为对角元 ${{expr:sc_diag_comp(B,1)}},{{expr:sc_diag_comp(B,2)}},{{expr:sc_diag_comp(B,3)}}$。两组特征值相同才相似，故相似性为 {{expr:is_similar(A)}}。

**步骤 3（惯性指数）：** $A$ 有 {{expr:ch56_meta(sc_posA)}} 个正特征值，$B$ 有 {{expr:ch56_meta(sc_posB)}} 个正对角元（两者均无零特征值）。正惯性指数相同则合同，故合同性为 {{expr:is_congruent(A)}}。`,
		},
	}
}

// Ch6_3: 给定二次型 f(x₁,x₂,x₃)=...，用正交变换 x=Qy 化为标准型，
// 填写 3 个标准型系数（特征值）和 3×3 正交变换矩阵 Q 各元（共 12 空）。
func buildChapter6_3() dsl.Problem {
	k := "Chapter6_3"
	ids := BlankIDs(k, 12)
	fds := make([]dsl.AnswerFieldDef, 0, 12)
	for i := 1; i <= 3; i++ {
		fds = append(fds, dsl.AnswerFieldDef{
			ID:     ids[i-1],
			Expr:   fmt.Sprintf("sym_eigenval(S,%d)", i),
			Layout: dsl.LayoutVectorComponent("lambda", i, "eigenvalues"),
			Judge: &dsl.AnswerJudgeSpec{
				Kind: "eigen_pair", EigenGroup: "E", EigenRole: "lambda",
				EigenColumn: i, MatrixVar: "S",
			},
		})
	}
	// Q 的 9 个元素（按行填；每一列对应一个特征向量）
	for row := 1; row <= 3; row++ {
		for col := 1; col <= 3; col++ {
			idx := 3 + (row-1)*3 + col
			fds = append(fds, dsl.AnswerFieldDef{
				ID:     ids[idx-1],
				Expr:   fmt.Sprintf("sym_eigenvec_comp(S,%d,%d)", col, row),
				Layout: dsl.LayoutMatrixCell("Q", row, col, 3, 3, "Q"),
				Judge: &dsl.AnswerJudgeSpec{
					Kind: "eigen_pair", EigenGroup: "E", EigenRole: "vec",
					EigenColumn: col, EigenComponent: row, MatrixVar: "S",
				},
			})
		}
	}
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`用正交变换化二次型 $f(x_1,x_2,x_3)={{expr}}$ 为标准型，填写三个标准型系数及正交变换矩阵 $Q$ 的 9 个元素（按行自上而下、从左到右；特征值与 $Q$ 的列顺序可任意对应，每一列允许整体乘以非零整数不影响判分）：%s`,
			joinBlankPlaceholders(ids)),
		Variables: map[string]dsl.Variable{
			// 与原题一致：S=aE+k·vvᵀ，有二重特征值，需在特征空间内做 Schmidt 正交化。
			"S": {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{"rule": "ch56_sym_nice_eigen", "mode": "repeated", "lambda_min": -6, "lambda_max": 6, "vec_max": 3, "norm_max": 14, "max_entry": 15}},
		},
		Derived: map[string]string{"expr": "quad_expr(S)"},
		Render:  map[string]string{"expr": "expr"},
		Answer:  dsl.AnswerSchema{FieldDefs: fds},
		Meta: map[string]interface{}{
			"bank_topic": "orthogonal_transform_standard_form",
			"solution_zh": `**解题思路：** 二次型的矩阵为 $S={{S}}$。正交变换化标准型即对 $S$ 正交相似对角化：标准型系数是 $S$ 的特征值，$Q$ 的列是两两正交的特征向量（单位化）。本题 $S-({{expr:ch56_meta(rep_a)}})E$ 秩为 1，有二重特征值，需在其特征空间内做 Schmidt 正交化。

**步骤 1（特征值）：** $S-({{expr:ch56_meta(rep_a)}})E=\begin{pmatrix}{{expr:ch56_mat(SmaE,1,1)}}&{{expr:ch56_mat(SmaE,1,2)}}&{{expr:ch56_mat(SmaE,1,3)}}\\{{expr:ch56_mat(SmaE,2,1)}}&{{expr:ch56_mat(SmaE,2,2)}}&{{expr:ch56_mat(SmaE,2,3)}}\\{{expr:ch56_mat(SmaE,3,1)}}&{{expr:ch56_mat(SmaE,3,2)}}&{{expr:ch56_mat(SmaE,3,3)}}\end{pmatrix}$ 各行都是 ${{expr:ch56_meta(v)}}$ 的倍数，故 ${{expr:ch56_meta(rep_a)}}$ 为二重特征值；由 $\operatorname{tr}S={{expr:ch56_meta(trS)}}$ 得另一特征值 ${{expr:ch56_meta(rep_b)}}$。标准型系数为 ${{expr:sym_eigenval(S,1)}},{{expr:sym_eigenval(S,2)}},{{expr:sym_eigenval(S,3)}}$。

**步骤 2（二重特征值的特征向量）：** $(S-({{expr:ch56_meta(rep_a)}})E)x=0$ 只剩一个方程，解空间是与 ${{expr:ch56_meta(v)}}$ 正交的平面。任取两个线性无关解后做 Schmidt 正交化：$\eta_2=\xi_2-\dfrac{\langle\xi_2,\xi_1\rangle}{\langle\xi_1,\xi_1\rangle}\xi_1$。

**步骤 3（单特征值的特征向量）：** 属于 ${{expr:ch56_meta(rep_b)}}$ 的特征向量可取 ${{expr:ch56_meta(v)}}$。

**步骤 4：** 一组正交特征向量（与上面三个系数依次对应）为
$({{expr:sym_eigenvec_comp(S,1,1)}},{{expr:sym_eigenvec_comp(S,1,2)}},{{expr:sym_eigenvec_comp(S,1,3)}})^T$，$({{expr:sym_eigenvec_comp(S,2,1)}},{{expr:sym_eigenvec_comp(S,2,2)}},{{expr:sym_eigenvec_comp(S,2,3)}})^T$，$({{expr:sym_eigenvec_comp(S,3,1)}},{{expr:sym_eigenvec_comp(S,3,2)}},{{expr:sym_eigenvec_comp(S,3,3)}})^T$。单位化后作为 $Q$ 的列，$x=Qy$ 即得 $f={{expr:sym_eigenval(S,1)}}y_1^2+({{expr:sym_eigenval(S,2)}})y_2^2+({{expr:sym_eigenval(S,3)}})y_3^2$。`,
		},
	}
}

// Ch6_4: 与原题一致：用配方法化二次型为标准型。S=LDLᵀ（L 单位下三角整数阵、主元不定号），
// 规定按 x1、x2、x3 顺序配方并令 y1=x1+l21x2+l31x3、y2=x2+l32x3、y3=x3，标准型系数 d_i 与
// 可逆变换 x=Cy（C=(Lᵀ)⁻¹，整数单位上三角）唯一，逐空标量判分。
func buildChapter6_4() dsl.Problem {
	k := "Chapter6_4"
	ids := BlankIDs(k, 12)
	fds := make([]dsl.AnswerFieldDef, 0, 12)
	for i := 1; i <= 3; i++ {
		fds = append(fds, dsl.AnswerFieldDef{
			ID:     ids[i-1],
			Expr:   fmt.Sprintf("ch56_meta(d%d)", i),
			Layout: dsl.LayoutVectorComponent("d", i, "standard form coefficients"),
		})
	}
	for row := 1; row <= 3; row++ {
		for col := 1; col <= 3; col++ {
			fds = append(fds, dsl.AnswerFieldDef{
				ID:     ids[3+(row-1)*3+col-1],
				Expr:   fmt.Sprintf("ch56_mat(C,%d,%d)", row, col),
				Layout: dsl.LayoutMatrixCell("C", row, col, 3, 3, "C"),
			})
		}
	}
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`用配方法（按 $x_1,x_2,x_3$ 的顺序依次配方）化二次型 $f(x_1,x_2,x_3)={{expr}}$ 为标准型 $f=d_1y_1^2+d_2y_2^2+d_3y_3^2$，依次填写 $d_1,d_2,d_3$，以及所用可逆变换 $x=Cy$ 的系数矩阵 $C$ 的 9 个元素（第 $i$ 行为 $x_i$ 关于 $y_1,y_2,y_3$ 的系数）：%s`,
			joinBlankPlaceholders(ids)),
		Variables: map[string]dsl.Variable{
			"S": {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{"rule": "ch56_ldl", "sign": "indef", "l_min": -3, "l_max": 3, "d_max": 5}},
		},
		Derived: map[string]string{"expr": "quad_expr(S)"},
		Render:  map[string]string{"expr": "expr"},
		Answer:  dsl.AnswerSchema{FieldDefs: fds},
		Meta: map[string]interface{}{
			"bank_topic": "standard_form_completing_square",
			"solution_zh": `**解题思路：** 配方法：先把含 $x_1$ 的项合并成一个完全平方，再对剩下的 $x_2,x_3$ 的二次型重复，最后令括号内的式子为新变量。

**步骤 1（对 $x_1$ 配方）：** 含 $x_1$ 的项为 ${{expr:mget(S,1,1)}}x_1^2+2\cdot({{expr:mget(S,1,2)}})x_1x_2+2\cdot({{expr:mget(S,1,3)}})x_1x_3$，提出 $x_1^2$ 的系数 ${{expr:ch56_meta(d1)}}$：
$$f={{expr:ch56_meta(d1)}}\bigl(x_1+({{expr:ch56_meta(l21)}})x_2+({{expr:ch56_meta(l31)}})x_3\bigr)^2+\bigl(\text{只含 }x_2,x_3\text{ 的剩余部分}\bigr)$$
剩余部分为 ${{expr:ch56_meta(d2)}}x_2^2+2\cdot({{expr:ch56_meta(m32)}})x_2x_3+\cdots$。

**步骤 2（对 $x_2$ 配方）：** 剩余部分 $={{expr:ch56_meta(d2)}}\bigl(x_2+({{expr:ch56_meta(l32)}})x_3\bigr)^2+({{expr:ch56_meta(d3)}})x_3^2$。于是
$$f={{expr:ch56_meta(d1)}}\bigl(x_1+({{expr:ch56_meta(l21)}})x_2+({{expr:ch56_meta(l31)}})x_3\bigr)^2+({{expr:ch56_meta(d2)}})\bigl(x_2+({{expr:ch56_meta(l32)}})x_3\bigr)^2+({{expr:ch56_meta(d3)}})x_3^2$$

**步骤 3（换元）：** 令 $y_1=x_1+({{expr:ch56_meta(l21)}})x_2+({{expr:ch56_meta(l31)}})x_3$，$y_2=x_2+({{expr:ch56_meta(l32)}})x_3$，$y_3=x_3$，得标准型 $f={{expr:ch56_meta(d1)}}y_1^2+({{expr:ch56_meta(d2)}})y_2^2+({{expr:ch56_meta(d3)}})y_3^2$。

**步骤 4（反解 $x$）：** 自下而上回代：$x_3=y_3$，$x_2=y_2+({{expr:ch56_mat(C,2,3)}})y_3$，$x_1=y_1+({{expr:ch56_mat(C,1,2)}})y_2+({{expr:ch56_mat(C,1,3)}})y_3$，即
$$C=\begin{pmatrix}{{expr:ch56_mat(C,1,1)}}&{{expr:ch56_mat(C,1,2)}}&{{expr:ch56_mat(C,1,3)}}\\{{expr:ch56_mat(C,2,1)}}&{{expr:ch56_mat(C,2,2)}}&{{expr:ch56_mat(C,2,3)}}\\{{expr:ch56_mat(C,3,1)}}&{{expr:ch56_mat(C,3,2)}}&{{expr:ch56_mat(C,3,3)}}\end{pmatrix}$$`,
		},
	}
}

// Ch6_5: 给定含参数 t 的二次型，求使二次型正定的 t 的取值范围 (a < t < b)。
// 使用 Sylvester 主子式条件推导 t 的范围。
func buildChapter6_5() dsl.Problem {
	k := "Chapter6_5"
	id := BlankIDs(k, 1)[0]
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`若二次型 $f(x_1,x_2,x_3)={{expr}}$ 为正定二次型，则参数 $t$ 的取值范围是 $t>{{blank:%s}}$`,
			id),
		Variables: map[string]dsl.Variable{
			// 与原题一致：S=LDLᵀ 去掉 S33 换成 t，Δ1、Δ2 与 t 无关且为正，下界为整数。
			"S": {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{"rule": "ch56_ldl_param", "l_min": -4, "l_max": 4, "d1_max": 2, "d2_max": 3}},
		},
		Derived: map[string]string{
			"expr":  "quad_expr_param(S)",
			"lower": "sylvester_lower(S)",
		},
		Render: map[string]string{"expr": "expr"},
		Answer: dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{
			{ID: id, Expr: "lower"},
		}},
		Meta: map[string]interface{}{
			"bank_topic": "positive_definite_t_range",
			"solution_zh": `**解题思路：** 正定 $\Leftrightarrow$ 各阶顺序主子式全大于 0。$t$ 只出现在 $S_{33}$，所以 $\Delta_1,\Delta_2$ 与 $t$ 无关，$\Delta_3$ 是 $t$ 的一次式，只给出 $t$ 的下界。

**步骤 1：** 由 $f$ 写出 $S=\begin{pmatrix}{{expr:mget(S,1,1)}}&{{expr:mget(S,1,2)}}&{{expr:mget(S,1,3)}}\\{{expr:mget(S,2,1)}}&{{expr:mget(S,2,2)}}&{{expr:mget(S,2,3)}}\\{{expr:mget(S,3,1)}}&{{expr:mget(S,3,2)}}&t\end{pmatrix}$。

**步骤 2：** $\Delta_1={{expr:mget(S,1,1)}}>0$，$\Delta_2=({{expr:mget(S,1,1)}})\times({{expr:mget(S,2,2)}})-({{expr:mget(S,1,2)}})^2={{expr:ch56_meta(delta2)}}>0$，均恒成立。

**步骤 3：** 计算 $\Delta_3=|S|$：用第 1 行消去下面两行的第 1 列，再用第 2 行消去第 3 行的第 2 列，得到上三角形，对角线为 ${{expr:ch56_meta(d1)}},\ {{expr:ch56_meta(d2)}},\ t-{{expr:ch56_meta(lower)}}$（等价于配方 $f={{expr:ch56_meta(d1)}}(x_1+({{expr:ch56_meta(l21)}})x_2+({{expr:ch56_meta(l31)}})x_3)^2+({{expr:ch56_meta(d2)}})(x_2+({{expr:ch56_meta(l32)}})x_3)^2+(t-{{expr:ch56_meta(lower)}})x_3^2$）。故
$$\Delta_3={{expr:ch56_meta(delta2)}}\,(t-{{expr:ch56_meta(lower)}})$$

**步骤 4：** 由 $\Delta_3>0$ 得 $t>{{expr:sylvester_lower(S)}}$。`,
		},
	}
}

func buildChapter6_6() dsl.Problem {
	k := "Chapter6_6"
	ids := BlankIDs(k, 10)
	fds := make([]dsl.AnswerFieldDef, 0, 10)
	// t value (1 blank)
	fds = append(fds, dsl.AnswerFieldDef{
		ID:   ids[0],
		Expr: "param_t(S)",
	})
	// 3×3 orthogonal transformation matrix Q (9 blanks)
	// 按行填写；每一列（特征向量）可整体缩放，故按列分组判共线。
	for i := 1; i <= 3; i++ {
		for j := 1; j <= 3; j++ {
			idx := 1 + (i-1)*3 + j
			fds = append(fds, dsl.AnswerFieldDef{
				ID:     ids[idx-1],
				Expr:   fmt.Sprintf("param_eigenvec_comp(S,%d,%d)", j, i),
				Layout: dsl.LayoutMatrixCell("P", i, j, 3, 3, "P"),
				Judge:  &dsl.AnswerJudgeSpec{Kind: "rational_line", LineGroup: fmt.Sprintf("p%d", j)},
			})
		}
	}
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`若二次型 $f(x_1,x_2,x_3)={{expr}}$ 经正交变换 $x=Py$ 化为标准型 $f=\lambda_1 y_1^2+\lambda_2 y_2^2+\lambda_3 y_3^2$（其中 $\lambda_1={{lambda1}}$，$\lambda_2={{lambda2}}$，$\lambda_3={{lambda3}}$），则参数 $t$={{blank:%s}}，正交变换矩阵 $P$ 的 9 个元素（按行自上而下、从左到右；每一列允许整体乘以非零整数不影响判分）：%s`,
			ids[0],
			joinBlankPlaceholders(ids[1:])),
		Variables: map[string]dsl.Variable{
			// 与原题一致：S 非对角、特征值互异（可含 0），由迹求 t，再求特征向量（自动正交）。
			"S": {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{"rule": "ch56_sym_nice_eigen", "mode": "distinct", "param_t": true, "allow_zero": true, "lambda_min": -9, "lambda_max": 12, "vec_max": 2, "max_entry": 15}},
		},
		Derived: map[string]string{
			"expr":    "quad_expr_param(S)",
			"lambda1": "param_eigenval(S,1)",
			"lambda2": "param_eigenval(S,2)",
			"lambda3": "param_eigenval(S,3)",
		},
		Render: map[string]string{"expr": "expr", "lambda1": "lambda1", "lambda2": "lambda2", "lambda3": "lambda3"},
		Answer: dsl.AnswerSchema{FieldDefs: fds},
		Meta: map[string]interface{}{
			"bank_topic": "parametric_orthogonal_transform",
			"solution_zh": `**解题思路：** 正交变换不改变特征值，标准型系数就是 $S$ 的特征值。利用 $\operatorname{tr}S=\lambda_1+\lambda_2+\lambda_3$ 直接求出 $t$；三个特征值互异，对应的特征向量自动两两正交，单位化后即为 $P$ 的列。

**步骤 1（由迹求 $t$）：** $S=\begin{pmatrix}{{expr:mget(S,1,1)}}&{{expr:mget(S,1,2)}}&{{expr:mget(S,1,3)}}\\{{expr:mget(S,2,1)}}&{{expr:mget(S,2,2)}}&{{expr:mget(S,2,3)}}\\{{expr:mget(S,3,1)}}&{{expr:mget(S,3,2)}}&t\end{pmatrix}$。$\operatorname{tr}S={{expr:ch56_meta(trace_rest)}}+t$，而 $\lambda_1+\lambda_2+\lambda_3=({{lambda1}})+({{lambda2}})+({{lambda3}})={{expr:ch56_meta(lambda_sum)}}$，故 $t={{expr:param_t(S)}}$。

**步骤 2（求特征向量）：** 代入 $t$ 后，分别解 $(S-\lambda_iE)x=0$：
- $\lambda_1={{lambda1}}$：$p_1=({{expr:param_eigenvec_comp(S,1,1)}},{{expr:param_eigenvec_comp(S,1,2)}},{{expr:param_eigenvec_comp(S,1,3)}})^T$；
- $\lambda_2={{lambda2}}$：$p_2=({{expr:param_eigenvec_comp(S,2,1)}},{{expr:param_eigenvec_comp(S,2,2)}},{{expr:param_eigenvec_comp(S,2,3)}})^T$；
- $\lambda_3={{lambda3}}$：$p_3=({{expr:param_eigenvec_comp(S,3,1)}},{{expr:param_eigenvec_comp(S,3,2)}},{{expr:param_eigenvec_comp(S,3,3)}})^T$。

**步骤 3：** 三者两两正交，单位化后按 $y_1,y_2,y_3$ 的顺序作为 $P$ 的列（每列也可按整数倍填写），则 $x=Py$ 把 $f$ 化为给定的标准型。`,
		},
	}
}
