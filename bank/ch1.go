package bank

import (
	"fmt"

	"github.com/neumathe/la-dsl/dsl"
)

func buildChapter1_1() dsl.Problem {
	k := "Chapter1_1"
	id := BlankIDs(k, 1)[0]
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title:   fmt.Sprintf(`三阶行列式 $D={{vA}}$ 等于 {{blank:%s}}`, id),
		Variables: map[string]dsl.Variable{
			"A": {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{"rule": "range", "min": -5, "max": 5}},
		},
		Derived: map[string]string{"d": "det(A)", "vA": "vmatrix_title(A)"},
		Render:  map[string]string{"vA": "vA"},
		Answer:  dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{{ID: id, Expr: "d"}}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 三阶行列式用按第一行展开（Laplace 展开法），每个代数余子式是一个二阶行列式。

**步骤 1：** 记矩阵元素为
$$a_{11}={{expr:mget(A,1,1)}},\quad a_{12}={{expr:mget(A,1,2)}},\quad a_{13}={{expr:mget(A,1,3)}}$$
$$a_{21}={{expr:mget(A,2,1)}},\quad a_{22}={{expr:mget(A,2,2)}},\quad a_{23}={{expr:mget(A,2,3)}}$$
$$a_{31}={{expr:mget(A,3,1)}},\quad a_{32}={{expr:mget(A,3,2)}},\quad a_{33}={{expr:mget(A,3,3)}}$$

**步骤 2：** 按第一行展开：
$$D = a_{11}A_{11} + a_{12}A_{12} + a_{13}A_{13}$$
其中 $A_{1j}=(-1)^{1+j}M_{1j}$，$M_{1j}$ 是删去第 1 行第 j 列后的二阶子行列式。

**步骤 3：** 计算三个代数余子式：

- $A_{11}=(-1)^{1+1}\cdot\begin{vmatrix}a_{22}&a_{23}\\a_{32}&a_{33}\end{vmatrix}=(+1)\cdot\begin{vmatrix}{{expr:mget(A,2,2)}}&{{expr:mget(A,2,3)}}\\{{expr:mget(A,3,2)}}&{{expr:mget(A,3,3)}}\end{vmatrix}=({{expr:mget(A,2,2)}})\times({{expr:mget(A,3,3)}})-({{expr:mget(A,2,3)}})\times({{expr:mget(A,3,2)}})={{expr:cofactor(A,1,1)}}$

- $A_{12}=(-1)^{1+2}\cdot\begin{vmatrix}a_{21}&a_{23}\\a_{31}&a_{33}\end{vmatrix}=(-1)\cdot\begin{vmatrix}{{expr:mget(A,2,1)}}&{{expr:mget(A,2,3)}}\\{{expr:mget(A,3,1)}}&{{expr:mget(A,3,3)}}\end{vmatrix}=-(({{expr:mget(A,2,1)}})\times({{expr:mget(A,3,3)}})-({{expr:mget(A,2,3)}})\times({{expr:mget(A,3,1)}}))={{expr:cofactor(A,1,2)}}$

- $A_{13}=(-1)^{1+3}\cdot\begin{vmatrix}a_{21}&a_{22}\\a_{31}&a_{32}\end{vmatrix}=(+1)\cdot\begin{vmatrix}{{expr:mget(A,2,1)}}&{{expr:mget(A,2,2)}}\\{{expr:mget(A,3,1)}}&{{expr:mget(A,3,2)}}\end{vmatrix}=({{expr:mget(A,2,1)}})\times({{expr:mget(A,3,2)}})-({{expr:mget(A,2,2)}})\times({{expr:mget(A,3,1)}})={{expr:cofactor(A,1,3)}}$

**步骤 4：** 代入求和：
$$D = {{expr:mget(A,1,1)}}\times({{expr:cofactor(A,1,1)}}) + {{expr:mget(A,1,2)}}\times({{expr:cofactor(A,1,2)}}) + {{expr:mget(A,1,3)}}\times({{expr:cofactor(A,1,3)}})$$

**步骤 5：** 化简得 $D={{d}}$。`,
		},
	}
}

func buildChapter1_2() dsl.Problem {
	k := "Chapter1_2"
	id := BlankIDs(k, 1)[0]
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title:   fmt.Sprintf(`四阶行列式 $D={{vA}}$ 等于 {{blank:%s}}`, id),
		Variables: map[string]dsl.Variable{
			// 与原题一致：各行为 (a,b,c,b) 的轮换，行和相等，可提公因子 a+2b+c；生成时保证 0<|D|≤1000。
			"A": {Kind: "matrix", Rows: 4, Cols: 4, Generator: map[string]interface{}{"rule": "ch12_cyclic_abcb", "min": 1, "max": 9}},
		},
		Derived: map[string]string{"d": "det(A)", "vA": "vmatrix_title(A)"},
		Render:  map[string]string{"vA": "vA"},
		Answer:  dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{{ID: id, Expr: "d"}}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 每一行都由 ${{expr:c12_a}},{{expr:c12_b}},{{expr:c12_c}},{{expr:c12_b}}$ 这四个数轮换排列而成，各行元素之和都等于 $a+2b+c={{expr:c12_s}}$（$a={{expr:c12_a}},b={{expr:c12_b}},c={{expr:c12_c}}$）。先把各列加到第 1 列提出公因子，再用行相减制造零。

**步骤 1：** 把第 2、3、4 列都加到第 1 列，第 1 列元素全变为 ${{expr:c12_s}}$，提出公因子：
$$D={{expr:c12_s}}\begin{vmatrix}1&{{expr:c12_b}}&{{expr:c12_c}}&{{expr:c12_b}}\\1&{{expr:c12_c}}&{{expr:c12_b}}&{{expr:c12_a}}\\1&{{expr:c12_b}}&{{expr:c12_a}}&{{expr:c12_b}}\\1&{{expr:c12_a}}&{{expr:c12_b}}&{{expr:c12_c}}\end{vmatrix}$$

**步骤 2：** $r_3-r_1$、$r_4-r_2$：
$$D={{expr:c12_s}}\begin{vmatrix}1&{{expr:c12_b}}&{{expr:c12_c}}&{{expr:c12_b}}\\1&{{expr:c12_c}}&{{expr:c12_b}}&{{expr:c12_a}}\\0&0&{{expr:c12_ac}}&0\\0&{{expr:c12_ac}}&0&{{expr:c12_ca}}\end{vmatrix}$$

**步骤 3：** 按第 3 行展开（只有 $(3,3)$ 元 ${{expr:c12_ac}}$ 非零，符号为正）：
$$D={{expr:c12_s}}\cdot({{expr:c12_ac}})\cdot\begin{vmatrix}1&{{expr:c12_b}}&{{expr:c12_b}}\\1&{{expr:c12_c}}&{{expr:c12_a}}\\0&{{expr:c12_ac}}&{{expr:c12_ca}}\end{vmatrix}$$
这个三阶行列式等于 $(c-a)(a+c-2b)=({{expr:c12_ca}})\times({{expr:c12_t}})$。

**步骤 4：** 一般地 $D=-(a-c)^2(a+c-2b)(a+2b+c)$，代入得 $D={{d}}$。`,
		},
	}
}

func buildChapter1_3() dsl.Problem {
	k := "Chapter1_3"
	id := BlankIDs(k, 1)[0]
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title:   fmt.Sprintf(`四阶行列式 $D={{vA}}$ 等于 {{blank:%s}}`, id),
		Variables: map[string]dsl.Variable{
			// 与原题一致：三对角矩阵 A=LU，逐行消元的倍数都是整数，消成上三角后 D 为对角元之积（|D|≤1000）。
			"A": {Kind: "matrix", Rows: 4, Cols: 4, Generator: map[string]interface{}{"rule": "ch12_tridiag_lu", "d_max": 6, "s_max": 3, "l_max": 4, "entry_max": 40}},
		},
		Derived: map[string]string{"d": "det(A)", "vA": "vmatrix_title(A)"},
		Render:  map[string]string{"vA": "vA"},
		Answer:  dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{{ID: id, Expr: "d"}}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 这是三对角行列式（只有主对角线和相邻两条对角线非零）。自上而下每次用上一行消去下一行主对角线左侧的元素，倍数恰好是整数，消完得到上三角行列式，$D$ 等于对角元之积。

**步骤 1：** $r_2-({{expr:c12_l2}})r_1$：第 2 行第 1 列 ${{expr:mget(A,2,1)}}=({{expr:c12_l2}})\times({{expr:mget(A,1,1)}})$ 被消去，第 2 行对角元变为 ${{expr:c12_d2}}$。

**步骤 2：** $r_3-({{expr:c12_l3}})r_2$：第 3 行第 2 列 ${{expr:mget(A,3,2)}}=({{expr:c12_l3}})\times({{expr:c12_d2}})$ 被消去，第 3 行对角元变为 ${{expr:c12_d3}}$。

**步骤 3：** $r_4-({{expr:c12_l4}})r_3$：第 4 行第 3 列 ${{expr:mget(A,4,3)}}=({{expr:c12_l4}})\times({{expr:c12_d3}})$ 被消去，第 4 行对角元变为 ${{expr:c12_d4}}$。

**步骤 4：** 此时为上三角行列式（倍加变换不改变行列式的值）：
$$D=({{expr:c12_d1}})\times({{expr:c12_d2}})\times({{expr:c12_d3}})\times({{expr:c12_d4}})={{d}}$$`,
		},
	}
}

func buildChapter1_4() dsl.Problem {
	k := "Chapter1_4"
	id := BlankIDs(k, 1)[0]
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title:   fmt.Sprintf(`7阶行列式 $D_n={{vA}}$ 的值等于 {{blank:%s}}`, id),
		Variables: map[string]dsl.Variable{
			"A": {
				Kind: "matrix", Rows: 7, Cols: 7,
				Generator: map[string]interface{}{
					// 与原题一致：主对角全 a、其余全 b；限制 a-b∈{±1,±2} 使 D=(a-b)^6(a+6b) 满足 0<|D|≤1000。
					"rule": "ch12_equidiag_small", "b_max": 3,
				},
			},
		},
		Derived: map[string]string{"d": "det(A)", "vA": "equidiagonal_title(A)"},
		Render:  map[string]string{"vA": "vA"},
		Answer:  dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{{ID: id, Expr: "d"}}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 这是一个"主对角线元素全为 $a$、其余所有元素全为 $b$"的等对角线行列式（并非三对角矩阵）。利用其特殊结构，可用特征值法直接给出闭式结果。

**步骤 1：** 识别矩阵结构。该 $n$ 阶矩阵可写成 $A=(a-b)I + bJ$，其中 $I$ 为单位阵、$J$ 为全 $1$ 矩阵：
- 主对角线元素全为 $a = a_{11} = {{expr:mget(A,1,1)}}$（验证：$a_{22}={{expr:mget(A,2,2)}}, a_{33}={{expr:mget(A,3,3)}}$ 等均等于 ${{expr:mget(A,1,1)}}$）
- 其余所有元素全为 $b = a_{12} = {{expr:mget(A,1,2)}}$（验证：$a_{23}={{expr:mget(A,2,3)}}, a_{34}={{expr:mget(A,3,4)}}$ 等均等于 ${{expr:mget(A,1,2)}}$）

**步骤 2：** 求特征值。每一行元素之和均为 $a+(n-1)b$，故全 $1$ 向量 $(1,1,\cdots,1)^T$ 是特征向量，对应特征值
$$\lambda_1 = a+(n-1)b$$
而任何分量之和为 $0$ 的向量 $x$ 满足 $Ax=(a-b)x$，故 $(a-b)$ 是特征值，其重数为 $n-1$：
$$\lambda_2 = a-b\quad(\text{重数 } n-1)$$

**步骤 3：** 行列式等于全部特征值之积：
$$D_n = \lambda_1\cdot\lambda_2^{\,n-1} = (a-b)^{n-1}\bigl(a+(n-1)b\bigr)$$

**步骤 4：** 代入 $n=7$，得
$$D_7 = (a-b)^{6}\,(a+6b)$$
将 $a={{expr:mget(A,1,1)}}$、$b={{expr:mget(A,1,2)}}$ 代入，最终得
$$D_7 = {{d}}$$`,
		},
	}
}

func buildChapter1_5() dsl.Problem {
	k := "Chapter1_5"
	id := BlankIDs(k, 1)[0]
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title:   fmt.Sprintf(`六阶行列式 $D_6={{vA}}$ 等于 {{blank:%s}}`, id),
		Variables: map[string]dsl.Variable{
			"A": {
				Kind: "matrix", Rows: 6, Cols: 6,
				// 与原题一致：X 形，第 i 与第 7-i 行/列构成 2×2 块，D_6 为三个块行列式之积。
				Generator: map[string]interface{}{"rule": "x_blocks", "min": -9, "max": 9, "block_det_max": 9},
			},
		},
		Derived: map[string]string{"d": "det(A)", "vA": "vmatrix_title(A)"},
		Render:  map[string]string{"vA": "vA"},
		Answer:  dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{{ID: id, Expr: "d"}}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 非零元呈"X"形：只出现在主对角线和副对角线上。第 1、6 行（列），第 2、5 行（列），第 3、4 行（列）各自构成一个 2×2 块，行列式等于三个二阶行列式之积。

**步骤 1：** 把行与列同时按 $1,6,2,5,3,4$ 的顺序重排。行和列做同一个置换，两次换号相互抵消，行列式不变，得到分块对角行列式：
$$D_6=\begin{vmatrix}{{expr:mget(A,1,1)}}&{{expr:mget(A,1,6)}}\\{{expr:mget(A,6,1)}}&{{expr:mget(A,6,6)}}\end{vmatrix}\cdot\begin{vmatrix}{{expr:mget(A,2,2)}}&{{expr:mget(A,2,5)}}\\{{expr:mget(A,5,2)}}&{{expr:mget(A,5,5)}}\end{vmatrix}\cdot\begin{vmatrix}{{expr:mget(A,3,3)}}&{{expr:mget(A,3,4)}}\\{{expr:mget(A,4,3)}}&{{expr:mget(A,4,4)}}\end{vmatrix}$$

**步骤 2：** 计算三个二阶行列式：
- $({{expr:mget(A,1,1)}})\times({{expr:mget(A,6,6)}})-({{expr:mget(A,1,6)}})\times({{expr:mget(A,6,1)}})={{expr:c12_det2(A,1,6,1,6)}}$；
- $({{expr:mget(A,2,2)}})\times({{expr:mget(A,5,5)}})-({{expr:mget(A,2,5)}})\times({{expr:mget(A,5,2)}})={{expr:c12_det2(A,2,5,2,5)}}$；
- $({{expr:mget(A,3,3)}})\times({{expr:mget(A,4,4)}})-({{expr:mget(A,3,4)}})\times({{expr:mget(A,4,3)}})={{expr:c12_det2(A,3,4,3,4)}}$。

**步骤 3：** $D_6=({{expr:c12_det2(A,1,6,1,6)}})\times({{expr:c12_det2(A,2,5,2,5)}})\times({{expr:c12_det2(A,3,4,3,4)}})={{d}}$。`,
		},
	}
}

func buildChapter1_6() dsl.Problem {
	k := "Chapter1_6"
	id := BlankIDs(k, 1)[0]
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title:   fmt.Sprintf(`行列式 $D={{vA}}$ 中代数余子式 $A_{24}={{blank:%s}}$`, id),
		Variables: map[string]dsl.Variable{
			// 与原题一致：a31=a33=0，删去第 2 行第 4 列后余子式含 (0,a32,0) 行，展开一次即降为二阶。
			"A": {Kind: "matrix", Rows: 4, Cols: 4, Generator: map[string]interface{}{"rule": "ch12_cofactor24_sparse", "min": -5, "max": 5}},
		},
		Derived: map[string]string{"A24": "cofactor(A,2,4)", "vA": "vmatrix_title(A)"},
		Render:  map[string]string{"vA": "vA"},
		Answer:  dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{{ID: id, Expr: "A24"}}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** $A_{24}=(-1)^{2+4}M_{24}=M_{24}$，$M_{24}$ 是删去第 2 行、第 4 列后的三阶行列式。注意原第 3 行去掉第 4 列后只剩 $(0,{{expr:mget(A,3,2)}},0)$，按这一行展开立刻降为二阶。

**步骤 1：** 删去第 2 行、第 4 列：
$$M_{24}=\begin{vmatrix}{{expr:mget(A,1,1)}}&{{expr:mget(A,1,2)}}&{{expr:mget(A,1,3)}}\\0&{{expr:mget(A,3,2)}}&0\\{{expr:mget(A,4,1)}}&{{expr:mget(A,4,2)}}&{{expr:mget(A,4,3)}}\end{vmatrix}$$

**步骤 2：** 按第 2 行展开，只有 $(2,2)$ 位置非零，符号 $(-1)^{2+2}=+1$：
$$M_{24}=({{expr:mget(A,3,2)}})\cdot\begin{vmatrix}{{expr:mget(A,1,1)}}&{{expr:mget(A,1,3)}}\\{{expr:mget(A,4,1)}}&{{expr:mget(A,4,3)}}\end{vmatrix}=({{expr:mget(A,3,2)}})\times\bigl(({{expr:mget(A,1,1)}})\times({{expr:mget(A,4,3)}})-({{expr:mget(A,1,3)}})\times({{expr:mget(A,4,1)}})\bigr)=({{expr:mget(A,3,2)}})\times({{expr:c12_m2}})$$

**步骤 3：** $A_{24}=M_{24}={{A24}}$。`,
		},
	}
}

func buildChapter1_7() dsl.Problem {
	k := "Chapter1_7"
	ids := BlankIDs(k, 3)
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`用Cramer法则解方程组 $${{eq}}$$ 其解为 $x_1={{blank:%s}},\;x_2={{blank:%s}},\;x_3={{blank:%s}}$（可填分数，如 a/b）`,
			ids[0], ids[1], ids[2]),
		Variables: map[string]dsl.Variable{
			// 与原题一致：系数矩阵为范德蒙德型（三列为 p,q,r 的 0~2 次幂），右端为 t 的幂，D 与 D_j 都可直接用范德蒙德公式。
			"A": {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{"rule": "ch12_vandermonde3", "node_min": -3, "node_max": 3, "t_min": -6, "t_max": 8}},
		},
		Derived: map[string]string{"eq": "cases_title(A,b)"},
		Render:  map[string]string{"eq": "eq"},
		Answer: dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{
			{ID: ids[0], Expr: "c12_x1"}, {ID: ids[1], Expr: "c12_x2"}, {ID: ids[2], Expr: "c12_x3"},
		}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 系数矩阵三列依次是 $p={{expr:c12_p}},\ q={{expr:c12_q}},\ r={{expr:c12_r}}$ 的 $0,1,2$ 次幂，常数项是 $t={{expr:c12_t}}$ 的 $0,1,2$ 次幂。$D$ 与把第 $j$ 列换成常数项后的 $D_j$ 都是范德蒙德行列式，直接用公式 $\begin{vmatrix}1&1&1\\x_1&x_2&x_3\\x_1^2&x_2^2&x_3^2\end{vmatrix}=(x_2-x_1)(x_3-x_1)(x_3-x_2)$。

**步骤 1：** $D=(q-p)(r-p)(r-q)={{expr:c12_D}}\neq 0$，方程组有唯一解。

**步骤 2：** 第 1 列换成 $(1,t,t^2)^T$，节点变为 $t,q,r$：$D_1=(q-t)(r-t)(r-q)={{expr:c12_D1}}$。

**步骤 3：** 第 2 列换成 $(1,t,t^2)^T$，节点变为 $p,t,r$：$D_2=(t-p)(r-p)(r-t)={{expr:c12_D2}}$。

**步骤 4：** 第 3 列换成 $(1,t,t^2)^T$，节点变为 $p,q,t$：$D_3=(q-p)(t-p)(t-q)={{expr:c12_D3}}$。

**步骤 5：** 由 Cramer 法则 $x_j=D_j/D$：
$$x_1=\frac{{{expr:c12_D1}}}{{{expr:c12_D}}}={{expr:c12_tex(c12_x1)}},\quad x_2=\frac{{{expr:c12_D2}}}{{{expr:c12_D}}}={{expr:c12_tex(c12_x2)}},\quad x_3=\frac{{{expr:c12_D3}}}{{{expr:c12_D}}}={{expr:c12_tex(c12_x3)}}$$`,
		},
	}
}

func buildChapter1_8_1() dsl.Problem {
	k := "Chapter1_8_1"
	id := BlankIDs(k, 1)[0]
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title:   fmt.Sprintf(`已知齐次线性方程组 $${{eq}}$$ 有非零解，则 $\lambda={{blank:%s}}$`, id),
		Variables: map[string]dsl.Variable{
			// 与原题一致：λ 出现在第 2 列两处（λ 与 λ+c），且 a31=-a11，r3+r1 后按第 1 列展开即得 λ 的一次方程。
			"A": {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{"rule": "ch12_lambda_two_cells", "a_max": 6, "entry_max": 5, "lambda_max": 10}},
		},
		Derived: map[string]string{"eq": "c12_lambda2_cases(A)"},
		Render:  map[string]string{"eq": "eq"},
		Answer:  dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{{ID: id, Expr: "lambda"}}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 齐次方程组有非零解 $\iff$ 系数行列式为 0。第 1 行与第 3 行的 $x_1$ 系数互为相反数，先 $r_3+r_1$ 把第 1 列化成只有一个非零元，再展开。

**步骤 1：** 系数行列式（记 $a={{expr:c12_a}},b={{expr:c12_b}},c={{expr:c12_c}},e={{expr:c12_e}},f={{expr:c12_f}}$）：
$$D=\begin{vmatrix}{{expr:c12_a}}&{{expr:c12_b}}&0\\0&\lambda&{{expr:c12_e}}\\{{expr:mget(A,3,1)}}&\lambda+({{expr:c12_c}})&{{expr:c12_f}}\end{vmatrix}$$

**步骤 2：** $r_3+r_1$：第 3 行变为 $\bigl(0,\ \lambda+({{expr:c12_c}})+({{expr:c12_b}}),\ {{expr:c12_f}}\bigr)=\bigl(0,\ \lambda+({{expr:c12_bc}}),\ {{expr:c12_f}}\bigr)$。

**步骤 3：** 按第 1 列展开：
$$D=({{expr:c12_a}})\begin{vmatrix}\lambda&{{expr:c12_e}}\\\lambda+({{expr:c12_bc}})&{{expr:c12_f}}\end{vmatrix}=({{expr:c12_a}})\bigl(({{expr:c12_f}})\lambda-({{expr:c12_e}})(\lambda+({{expr:c12_bc}}))\bigr)=({{expr:c12_a}})\bigl(({{expr:c12_fe}})\lambda-({{expr:c12_ebc}})\bigr)$$

**步骤 4：** 令 $D=0$：$({{expr:c12_fe}})\lambda={{expr:c12_ebc}}$，得 $\lambda={{expr:lambda}}$。`,
		},
	}
}

func buildChapter1_8_2() dsl.Problem {
	k := "Chapter1_8_2"
	id := BlankIDs(k, 1)[0]
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title:   fmt.Sprintf(`已知齐次线性方程组 $${{eq}}$$ 有非零解，则 $\lambda={{blank:%s}}$`, id),
		Variables: map[string]dsl.Variable{
			"A": {
				Kind: "matrix", Rows: 3, Cols: 3,
				Generator: map[string]interface{}{
					"rule": "lambda_linear_det_zero", "param_var": "lambda",
					"param_row": 3, "param_col": 3,
					"entry_min": -8, "entry_max": 8, "lambda_min": -12, "lambda_max": 12,
					"max_attempts": 120,
				},
			},
		},
		Derived: map[string]string{"eq": "lambda_cases_title(A)"},
		Render:  map[string]string{"eq": "eq"},
		Answer:  dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{{ID: id, Expr: "lambda"}}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 齐次线性方程组 $Ax=0$ 有非零解的充分必要条件是系数行列式 $\det(A)=0$。

**步骤 1：** 原方程组 ${{eq}}$，系数矩阵 $A$ 为：
$$A=\begin{pmatrix}{{expr:mget(A,1,1)}}&{{expr:mget(A,1,2)}}&{{expr:mget(A,1,3)}}\\{{expr:mget(A,2,1)}}&{{expr:mget(A,2,2)}}&{{expr:mget(A,2,3)}}\\{{expr:mget(A,3,1)}}&{{expr:mget(A,3,2)}}&\lambda\end{pmatrix}$$
其中第 $(3,3)$ 位置为参数 $\lambda$（即 $a_{33}=\lambda$），其余元素均为已知常数。

**步骤 2：** 计算 $\det(A)$。按第三行展开：
$$\det(A) = a_{31}A_{31} + a_{32}A_{32} + a_{33}A_{33}$$
$$= {{expr:mget(A,3,1)}}\cdot A_{31} + {{expr:mget(A,3,2)}}\cdot A_{32} + \lambda\cdot A_{33}$$

各代数余子式：
- $A_{31}=(-1)^{3+1}\cdot\begin{vmatrix}{{expr:mget(A,1,2)}}&{{expr:mget(A,1,3)}}\\{{expr:mget(A,2,2)}}&{{expr:mget(A,2,3)}}\end{vmatrix} = (+1)\cdot\left(({{expr:mget(A,1,2)}})\cdot({{expr:mget(A,2,3)}}) - ({{expr:mget(A,1,3)}})\cdot({{expr:mget(A,2,2)}})\right)$
- $A_{32}=(-1)^{3+2}\cdot\begin{vmatrix}{{expr:mget(A,1,1)}}&{{expr:mget(A,1,3)}}\\{{expr:mget(A,2,1)}}&{{expr:mget(A,2,3)}}\end{vmatrix} = (-1)\cdot\left(({{expr:mget(A,1,1)}})\cdot({{expr:mget(A,2,3)}}) - ({{expr:mget(A,1,3)}})\cdot({{expr:mget(A,2,1)}})\right)$
- $A_{33}=(-1)^{3+3}\cdot\begin{vmatrix}{{expr:mget(A,1,1)}}&{{expr:mget(A,1,2)}}\\{{expr:mget(A,2,1)}}&{{expr:mget(A,2,2)}}\end{vmatrix} = (+1)\cdot\left(({{expr:mget(A,1,1)}})\cdot({{expr:mget(A,2,2)}}) - ({{expr:mget(A,1,2)}})\cdot({{expr:mget(A,2,1)}})\right)$

**步骤 3：** 将以上代入展开式，整理得 $\det(A)$ 关于 $\lambda$ 的表达式。由于 $\lambda$ 仅出现在一个位置，$\det(A)$ 是 $\lambda$ 的一次多项式：
$$\det(A) = {{expr:mget(A,3,1)}}\cdot A_{31} + {{expr:mget(A,3,2)}}\cdot A_{32} + \lambda\cdot A_{33}$$

即：
$$\det(A) = \lambda\cdot A_{33} + \left({{expr:mget(A,3,1)}}\cdot A_{31} + {{expr:mget(A,3,2)}}\cdot A_{32}\right)$$

其中 $A_{33}$ 和括号内的常数项均可由已知矩阵元素算出。

**步骤 4：** 令 $\det(A)=0$，解出 $\lambda$：
$$\lambda = -\frac{{{expr:mget(A,3,1)}}\cdot A_{31} + {{expr:mget(A,3,2)}}\cdot A_{32}}{A_{33}} = {{expr:lambda}}$$

**步骤 5（验算）：** 将 $\lambda={{expr:lambda}}$ 代回矩阵 $A$ 的第 $(3,3)$ 位置，重新计算行列式验证 $\det(A)=0$，确认方程组确有非零解。`,
		},
	}
}
