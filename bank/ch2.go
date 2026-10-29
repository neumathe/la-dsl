package bank

import (
	"fmt"

	"github.com/neumathe/la-dsl/dsl"
)

func invTitlePlaceholders(key string, n int) string {
	ids := BlankIDs(key, n*n)
	s := ""
	for _, id := range ids {
		s += fmt.Sprintf(` ${{blank:%s}}$`, id)
	}
	return s
}

func buildChapter2_4_1() dsl.Problem {
	k := "Chapter2_4_1"
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title:   fmt.Sprintf(`设矩阵 $A={{A}}$，则 $A^{-1}$ 为：%s`, invTitlePlaceholders(k, 3)),
		Variables: map[string]dsl.Variable{
			"A": {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{"rule": "lower_unit", "min": -4, "max": 4}},
		},
		Derived: map[string]string{"Inv": "inv(A)"},
		Render:  map[string]string{"A": "A"},
		Answer:  dsl.AnswerSchema{FieldDefs: MatrixFieldDefsSquare(k, 3, "Inv", "A^{-1}")},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 对三阶下三角单位矩阵 $A$，用初等行变换法 $(A|E)\to(E|A^{-1})$ 求逆矩阵。

**步骤 1：** 写出矩阵 $A=\begin{bmatrix}a_{11}&a_{12}&a_{13}\\a_{21}&a_{22}&a_{23}\\a_{31}&a_{32}&a_{33}\end{bmatrix}=\begin{bmatrix}{{expr:mget(A,1,1)}}&{{expr:mget(A,1,2)}}&{{expr:mget(A,1,3)}}\\{{expr:mget(A,2,1)}}&{{expr:mget(A,2,2)}}&{{expr:mget(A,2,3)}}\\{{expr:mget(A,3,1)}}&{{expr:mget(A,3,2)}}&{{expr:mget(A,3,3)}}\end{bmatrix}$，构造增广矩阵 $(A|E)$。

**步骤 2：** 因 $A$ 为下三角单位矩阵（对角元全为 1），变换过程为从第 2 行开始逐行消去下三角非零元，再将右半部分对应的初等变换结果保留。具体地：
- 用第 1 行消第 2、3 行第 1 列：以第 1 行为主元行，分别用其消去第 2 行的首列元素 $a_{21}=({{expr:mget(A,2,1)}})$ 与第 3 行的首列元素 $a_{31}=({{expr:mget(A,3,1)}})$，即各行减去相应倍数的第 1 行使该列元素化为 0；
- 用第 2 行消第 3 行第 2 列：第 3 行加 $-a_{32}'$ 倍第 2 行（$a_{32}'$ 为第 1 步消去后的值）。

**步骤 3：** 左半部分化为 $E$ 后，右半部分即为 $A^{-1}={{Inv}}$。

**步骤 4：** 验证 $AA^{-1}={{expr:matmul(A,Inv)}}=I_3$（单位矩阵），确认求逆正确。`,
		},
	}
}

func buildChapter2_4_2() dsl.Problem {
	k := "Chapter2_4_2"
	fds := MatrixFieldDefsSquare(k, 4, "Inv", "A^{-1}")
	for i := range fds {
		// A^{-1} 含分数 1/a，按有理数取值（mget 只支持整数矩阵）。
		fds[i].Expr = fmt.Sprintf("c12_invq(A,%d,%d)", i/4+1, i%4+1)
	}
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title:   fmt.Sprintf(`设 $A={{A}}$，则 $A^{-1}$ 为（可填分数，如 a/b）：%s`, invTitlePlaceholders(k, 4)),
		Variables: map[string]dsl.Variable{
			// 与原题一致：A=diag(a, M) 分块对角，det M=1，A^{-1}=diag(1/a, M^{-1})。
			"A": {Kind: "matrix", Rows: 4, Cols: 4, Generator: map[string]interface{}{"rule": "ch12_blockdiag_1_3", "a_max": 5, "m_max": 2, "inv_max": 30}},
		},
		Render: map[string]string{"A": "A"},
		Answer: dsl.AnswerSchema{FieldDefs: fds},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** $A$ 第 1 行、第 1 列除 $a_{11}$ 外全为 0，是分块对角矩阵 $A=\begin{bmatrix}a&O\\O&M\end{bmatrix}$，其中 $a={{expr:c12_a}}$，$M={{expr:c12_M}}$。分块对角矩阵的逆等于各块分别求逆：$A^{-1}=\begin{bmatrix}a^{-1}&O\\O&M^{-1}\end{bmatrix}$。

**步骤 1：** $a^{-1}=\dfrac{1}{{{expr:c12_a}}}$。

**步骤 2：** 对三阶块 $M$ 做初等行变换 $(M\,|\,E)\to(E\,|\,M^{-1})$（$\det M=1$，逆矩阵为整数矩阵）：$M^{-1}={{expr:c12_Minv}}$。可验证 $MM^{-1}={{expr:matmul(c12_M,c12_Minv)}}=E$。

**步骤 3：** 拼回分块对角：
$$A^{-1}={{expr:c12_invq_tex(A)}}$$`,
		},
	}
}

func buildChapter2_4_3() dsl.Problem {
	k := "Chapter2_4_3"
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title:   fmt.Sprintf(`设 $A={{A}}$，则 $A^{-1}$ 为：%s`, invTitlePlaceholders(k, 4)),
		Variables: map[string]dsl.Variable{
			"A": {Kind: "matrix", Rows: 4, Cols: 4, Generator: map[string]interface{}{"rule": "lower_unit", "min": -4, "max": 4}},
		},
		Derived: map[string]string{"Inv": "inv(A)"},
		Render:  map[string]string{"A": "A"},
		Answer:  dsl.AnswerSchema{FieldDefs: MatrixFieldDefsSquare(k, 4, "Inv", "A^{-1}")},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 四阶下三角单位矩阵求逆——初等行变换法 $(A|E)\to(E|A^{-1})$。

**步骤 1：** 写出矩阵 $A=\begin{bmatrix}{{expr:mget(A,1,1)}}&{{expr:mget(A,1,2)}}&{{expr:mget(A,1,3)}}&{{expr:mget(A,1,4)}}\\{{expr:mget(A,2,1)}}&{{expr:mget(A,2,2)}}&{{expr:mget(A,2,3)}}&{{expr:mget(A,2,4)}}\\{{expr:mget(A,3,1)}}&{{expr:mget(A,3,2)}}&{{expr:mget(A,3,3)}}&{{expr:mget(A,3,4)}}\\{{expr:mget(A,4,1)}}&{{expr:mget(A,4,2)}}&{{expr:mget(A,4,3)}}&{{expr:mget(A,4,4)}}\end{bmatrix}$，构造增广矩阵 $(A|E)$。

**步骤 2：** $A$ 为下三角单位矩阵，逐列从下到上消去非对角元：
- 第 4 行作为主元行，消去第 3、2、1 行对应列的元素；
- 依次处理第 3、2 列，各主元行消去上方行对应元素。

**步骤 3：** 左半化为 $I_4$ 后右半部分即为 $A^{-1}={{Inv}}$。

**步骤 4：** 验证 $AA^{-1}={{expr:matmul(A,Inv)}}=I_4$，确认结果正确。`,
		},
	}
}

func buildChapter2_7_1() dsl.Problem {
	k := "Chapter2_7_1"
	return elemPAequalsC(k,
		"E", [][]interface{}{{1, 0, 0}, {0, 1, 1}, {0, 0, 1}},
		"S", [][]interface{}{{0, 1, 0}, {1, 0, 0}, {0, 0, 1}},
		fmt.Sprintf(`设三阶矩阵 $A={{A}}$，交换 $A$ 的第 2 行和第 1 行得到矩阵 $B$，将矩阵 $B$ 的第 3 行的 1 倍加到第 2 行得到矩阵 $C$，则满足 $PA=C$ 的矩阵 $P$：%s`, invTitlePlaceholders(k, 3)),
		map[string]interface{}{
			"solution_zh": `**解题思路：** 每步行变换对应一个初等矩阵，$PA=C$ 中 $P$ 是各步初等矩阵之积（后做变换在左）。

**步骤 1：** 第一步"交换第 1 行和第 2 行"对应初等矩阵 $S=\begin{bmatrix}0&1&0\\1&0&0\\0&0&1\end{bmatrix}$，即 $B=SA$。

**步骤 2：** 第二步"将第 3 行的 1 倍加到第 2 行"对应初等矩阵 $E=\begin{bmatrix}1&0&0\\0&1&1\\0&0&1\end{bmatrix}$，即 $C=EB=ESA$。

**步骤 3：** 因此 $P=E\cdot S={{P}}$（先做的变换 $S$ 在右侧）。

**步骤 4：** 验证 $PA={{expr:matmul(P,A)}}={{C}}$，与题中 $C$ 一致，求 $P$ 正确。`,
		},
	)
}

func buildChapter2_7_2() dsl.Problem {
	k := "Chapter2_7_2"
	return elemPAequalsC(k,
		"D", [][]interface{}{{3, 0, 0}, {0, 1, 0}, {0, 0, 1}},
		"S", [][]interface{}{{1, 0, 0}, {0, 0, 1}, {0, 1, 0}},
		fmt.Sprintf(`设三阶矩阵 $A={{A}}$，交换 $A$ 的第 2 行和第 3 行得到矩阵 $B$，将矩阵 $B$ 的第 1 行乘以数 3 得到矩阵 $C$，则满足 $PA=C$ 的矩阵 $P$：%s`, invTitlePlaceholders(k, 3)),
		map[string]interface{}{
			"solution_zh": `**解题思路：** 每步行变换对应一个初等矩阵，$P$ 是各步初等矩阵之积。

**步骤 1：** "交换第 2 行和第 3 行"对应初等矩阵 $S=\begin{bmatrix}1&0&0\\0&0&1\\0&1&0\end{bmatrix}$，即 $B=SA$。

**步骤 2：** "将第 1 行乘以 3"对应初等矩阵 $D=\begin{bmatrix}3&0&0\\0&1&0\\0&0&1\end{bmatrix}$，即 $C=DB=DSA$。

**步骤 3：** 因此 $P=D\cdot S={{P}}$（先做 $S$ 在右侧）。

**步骤 4：** 验证 $PA={{expr:matmul(P,A)}}={{C}}$，与题中 $C$ 一致。`,
		},
	)
}

func buildChapter2_7_3() dsl.Problem {
	k := "Chapter2_7_3"
	return elemPAequalsC(k,
		"E2", [][]interface{}{{1, 0, 0}, {0, -5, 0}, {0, 0, 1}},
		"E1", [][]interface{}{{1, 0, 0}, {0, 1, 0}, {4, 0, 1}},
		fmt.Sprintf(`设三阶矩阵 $A={{A}}$，将矩阵 $A$ 的第 1 行的 4 倍加到第 3 行得到矩阵 $B$，将矩阵 $B$ 的第 2 行乘以数 $-5$ 得到矩阵 $C$，则满足 $PA=C$ 的矩阵 $P$：%s`, invTitlePlaceholders(k, 3)),
		map[string]interface{}{
			"solution_zh": `**解题思路：** 每步行变换对应一个初等矩阵，$P$ 是各步初等矩阵之积。

**步骤 1：** "将第 1 行的 4 倍加到第 3 行"对应初等矩阵 $E_1=\begin{bmatrix}1&0&0\\0&1&0\\4&0&1\end{bmatrix}$，即 $B=E_1A$。

**步骤 2：** "将第 2 行乘以 $-5$"对应初等矩阵 $E_2=\begin{bmatrix}1&0&0\\0&-5&0\\0&0&1\end{bmatrix}$，即 $C=E_2B=E_2E_1A$。

**步骤 3：** 因此 $P=E_2\cdot E_1={{P}}$（先做 $E_1$ 在右侧）。

**步骤 4：** 验证 $PA={{expr:matmul(P,A)}}={{C}}$，与题中 $C$ 一致。`,
		},
	)
}

func elemPAequalsC(key, leftName string, left [][]interface{}, rightName string, right [][]interface{}, title string, meta map[string]interface{}) dsl.Problem {
	return dsl.Problem{
		ID:      ProblemID(key),
		Version: "bank-v1",
		Title:   title,
		Variables: map[string]dsl.Variable{
			leftName:  {Kind: "matrix", Rows: 3, Cols: 3, Fixed: left},
			rightName: {Kind: "matrix", Rows: 3, Cols: 3, Fixed: right},
			"A":       {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{"rule": "full_rank", "min": -5, "max": 5}},
		},
		Derived: map[string]string{
			"P": fmt.Sprintf("matmul(%s,%s)", leftName, rightName),
			"C": "matmul(P,A)",
		},
		Render: map[string]string{"A": "A"},
		Answer: dsl.AnswerSchema{FieldDefs: MatrixFieldDefsSquare(key, 3, "P", "P")},
		Meta:   meta,
	}
}

func buildChapter2_6() dsl.Problem {
	k := "Chapter2_6"
	id := BlankIDs(k, 1)[0]
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title:   fmt.Sprintf(`设 $A={{A}}$，$B$ 满足 $AB=3A-B$，填写 $\det(B)$（可填分数，如 a/b）：{{blank:%s}}`, id),
		Variables: map[string]dsl.Variable{
			// 与原题一致：A 第 1 行为 (a,0,0)，|A| 与 |A+E| 都按第 1 行展开；|B|=27|A|/|A+E|，可为分数。
			"A": {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{"rule": "ch12_ab_kab", "k": 3, "a_max": 3, "entry_max": 4}},
		},
		Render: map[string]string{"A": "A"},
		Answer: dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{{ID: id, Expr: "c12_detB"}}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 不必求出 $B$。由 $AB=3A-B$ 得 $(A+E)B=3A$，两边取行列式：$|A+E|\,|B|=3^3|A|$，即 $|B|=\dfrac{27|A|}{|A+E|}$。$A$ 的第 1 行只有 $a_{11}$ 非零，$|A|$、$|A+E|$ 都按第 1 行展开。

**步骤 1：** $|A|=({{expr:c12_a}})\cdot\begin{vmatrix}{{expr:mget(A,2,2)}}&{{expr:mget(A,2,3)}}\\{{expr:mget(A,3,2)}}&{{expr:mget(A,3,3)}}\end{vmatrix}=({{expr:c12_a}})\times({{expr:c12_detM}})={{expr:c12_detA}}$。

**步骤 2：** $A+E$ 的第 1 行为 $({{expr:c12_a1}},0,0)$，右下 2×2 块为 $M+E$（对角元各加 1），$|M+E|={{expr:c12_detMpE}}$，故 $|A+E|=({{expr:c12_a1}})\times({{expr:c12_detMpE}})={{expr:c12_detApE}}\neq0$。

**步骤 3：** $|B|=\dfrac{27\times({{expr:c12_detA}})}{{{expr:c12_detApE}}}={{expr:c12_tex(c12_detB)}}$。`,
		},
	}
}

func buildChapter2_2() dsl.Problem {
	k := "Chapter2_2"
	ids := BlankIDs(k, 8)
	fds := append(
		MatrixFieldDefsRectIDs(ids, 0, 2, 2, "A2", "A^2"),
		MatrixFieldDefsRectIDs(ids, 4, 2, 2, "A5", "A^5")...,
	)
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title:   fmt.Sprintf(`设 $A={{A}}$，求 $A^2$ 与 $A^5$：%s`, joinBlankPlaceholders(ids)),
		Variables: map[string]dsl.Variable{
			// 与原题一致：A 秩为 1（A=uv^T），A^2=tr(A)A，A^5=tr(A)^4A；生成时保证 tr≠0 且 A^5 元素 ≤1000。
			"A": {Kind: "matrix", Rows: 2, Cols: 2, Generator: map[string]interface{}{"rule": "ch12_rank1_trace", "min": -3, "max": 3}},
		},
		Derived: map[string]string{"A2": "pow(A,2)", "A5": "pow(A,5)"},
		Render:  map[string]string{"A": "A"},
		Answer:  dsl.AnswerSchema{FieldDefs: fds},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** $\det A=({{expr:mget(A,1,1)}})\times({{expr:mget(A,2,2)}})-({{expr:mget(A,1,2)}})\times({{expr:mget(A,2,1)}})=0$，两行成比例，$A$ 的秩为 1，可写成 $A=uv^T$（列向量乘行向量）。于是
$$A^2=u(v^Tu)v^T=\operatorname{tr}(A)\,A,\qquad A^n=\operatorname{tr}(A)^{n-1}A,$$
不必逐次相乘。

**步骤 1：** $\operatorname{tr}(A)=({{expr:mget(A,1,1)}})+({{expr:mget(A,2,2)}})={{expr:c12_tr}}$。

**步骤 2：** $A^2=\operatorname{tr}(A)\,A=({{expr:c12_tr}})A={{A2}}$。

**步骤 3：** $A^5=\operatorname{tr}(A)^4A=({{expr:c12_tr}})^4A={{expr:c12_tr4}}A={{A5}}$。`,
		},
	}
}

func buildChapter2_3() dsl.Problem {
	k := "Chapter2_3"
	ids := BlankIDs(k, 8)
	fds := append(
		// (P^{-1}AP)^8 = P^{-1}A^8P，必须用相似变换后的矩阵 P_inv_A8_P，
		// 而不是 A8（=A^8 本身）；否则与题面要求的量不一致，会判错正确答案。
		MatrixFieldDefsRectIDs(ids, 0, 2, 2, "P_inv_A8_P", `(P^{-1}AP)^8`),
		MatrixFieldDefsRectIDs(ids, 4, 2, 2, "A7", "A^7")...,
	)
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title:   fmt.Sprintf(`设 $A={{A}}$，$P={{P}}$，求 $(P^{-1}AP)^8$ 与 $A^7$：%s`, joinBlankPlaceholders(ids)),
		Variables: map[string]dsl.Variable{
			// 与原题一致：A=kE 为数量矩阵，P^{-1}AP=A，考查可交换性而非硬算高次幂。
			"A":  {Kind: "matrix", Rows: 2, Cols: 2, Generator: map[string]interface{}{"rule": "scalar_identity", "values": []interface{}{-2, 2}, "lambda_var": "k"}},
			"PU": {Kind: "matrix", Rows: 2, Cols: 2, Generator: map[string]interface{}{"rule": "upper_unit", "min": -4, "max": 4}},
			"PL": {Kind: "matrix", Rows: 2, Cols: 2, Generator: map[string]interface{}{"rule": "lower_unit", "min": -4, "max": 4}},
		},
		Derived: map[string]string{
			"A7":         "pow(A,7)",
			"A8":         "pow(A,8)",
			"P":          "matmul(PU,PL)",
			"InvP":       "inv(P)",
			"A8P":        "matmul(A8,P)",
			"P_A8P":      "matmul(P,A8P)",
			"InvP_A8P":   "matmul(InvP,A8P)",
			"P_inv_A8_P": "InvP_A8P",
			"P_A8_P_inv": "P_A8P",
		},
		Render: map[string]string{"A": "A", "P": "P"},
		Answer: dsl.AnswerSchema{FieldDefs: fds},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** $A={{expr:k}}E$ 是数量矩阵，与任意同阶矩阵可交换，因此 $P^{-1}AP=P^{-1}({{expr:k}}E)P={{expr:k}}E=A$，无需计算 $P^{-1}$。

**步骤 1：** $(P^{-1}AP)^8=A^8=({{expr:k}}E)^8=({{expr:k}})^8E={{P_inv_A8_P}}$。

**步骤 2：** $A^7=({{expr:k}}E)^7=({{expr:k}})^7E={{A7}}$。`,
		},
	}
}

func buildChapter2_1() dsl.Problem {
	k := "Chapter2_1"
	ids := BlankIDs(k, 16)
	fds := append(
		MatrixFieldDefsRectIDs(ids, 0, 4, 2, "AB", "AB"),
		MatrixFieldDefsRectIDs(ids, 8, 4, 2, "U", "AB+AC^T")...,
	)
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title:   fmt.Sprintf(`设 $A={{A}}$，$B={{B}}$，$C={{C}}$，求 $AB$ 与 $AB+AC^T$：%s`, joinBlankPlaceholders(ids)),
		Variables: map[string]dsl.Variable{
			"A": {Kind: "matrix", Rows: 4, Cols: 3, Generator: map[string]interface{}{"rule": "range", "min": -4, "max": 4}},
			"B": {Kind: "matrix", Rows: 3, Cols: 2, Generator: map[string]interface{}{"rule": "range", "min": -4, "max": 4}},
			"C": {Kind: "matrix", Rows: 2, Cols: 3, Generator: map[string]interface{}{"rule": "range", "min": -4, "max": 4}},
		},
		Derived: map[string]string{
			"AB": "matmul(A,B)",
			"tC": "transpose(C)",
			"AC": "matmul(A,tC)",
			"U":  "matadd(AB,AC)",
		},
		Render: map[string]string{"A": "A", "B": "B", "C": "C"},
		Answer: dsl.AnswerSchema{FieldDefs: fds},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 矩阵乘法按行·列内积计算——$(AB)_{ij}=\sum_k a_{ik}b_{kj}$；加法对应位置相加；转置互换行和列。

**步骤 1：** $A$（$4\times 3$）乘 $B$（$3\times 2$）得 $AB$（$4\times 2$）。以第 1 行为例：
- $(AB)_{11}=a_{11}b_{11}+a_{12}b_{21}+a_{13}b_{31}=({{expr:mget(A,1,1)}})\times({{expr:mget(B,1,1)}})+({{expr:mget(A,1,2)}})\times({{expr:mget(B,2,1)}})+({{expr:mget(A,1,3)}})\times({{expr:mget(B,3,1)}})={{expr:mget(AB,1,1)}}$；
- $(AB)_{12}=a_{11}b_{12}+a_{12}b_{22}+a_{13}b_{32}=({{expr:mget(A,1,1)}})\times({{expr:mget(B,1,2)}})+({{expr:mget(A,1,2)}})\times({{expr:mget(B,2,2)}})+({{expr:mget(A,1,3)}})\times({{expr:mget(B,3,2)}})={{expr:mget(AB,1,2)}}$。
其余行类似计算，得到 $AB={{AB}}$。

**步骤 2：** $C^T={{tC}}$（$C$ 的行列互换，变为 $3\times 2$）。$A$（$4\times 3$）乘 $C^T$（$3\times 2$）得 $AC^T={{AC}}$（$4\times 2$）。

**步骤 3：** $AB+AC^T$ 为两 $4\times 2$ 矩阵对应位置相加：$(AB+AC^T)_{ij}=(AB)_{ij}+(AC^T)_{ij}$，结果为 $AB+AC^T={{U}}$。`,
		},
	}
}

func buildChapter2_5_2() dsl.Problem {
	k := "Chapter2_5_2"
	ids := BlankIDs(k, 21)
	fds := append(
		append(
			MatrixFieldDefsRectIDs(ids, 0, 3, 3, "Inv", "A^{-1}"),
			MatrixFieldDefsRectIDs(ids, 9, 3, 2, "D", "C-B")...,
		),
		MatrixFieldDefsRectIDs(ids, 15, 3, 2, "X", "X")...,
	)
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title:   fmt.Sprintf(`设 $A={{A}}$，$B={{B}}$，$C={{C}}$，求 $A^{-1}$、$C-B$ 及 $AX+B=C$ 的解 $X$：%s`, joinBlankPlaceholders(ids)),
		Variables: map[string]dsl.Variable{
			"A": {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{"rule": "lower_unit", "min": -5, "max": 5}},
			"B": {Kind: "matrix", Rows: 3, Cols: 2, Generator: map[string]interface{}{"rule": "range", "min": -6, "max": 6}},
			"C": {Kind: "matrix", Rows: 3, Cols: 2, Generator: map[string]interface{}{"rule": "range", "min": -6, "max": 6}},
		},
		Derived: map[string]string{
			"Inv": "inv(A)",
			"D":   "matsub(C,B)",
			"X":   "matmul(Inv,D)",
		},
		Render: map[string]string{"A": "A", "B": "B", "C": "C"},
		Answer: dsl.AnswerSchema{FieldDefs: fds},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 矩阵方程 $AX+B=C$ 化为 $AX=C-B$，左乘 $A^{-1}$ 得 $X=A^{-1}(C-B)$。

**步骤 1：** $AX+B=C$ 移项得 $AX=C-B$。计算 $C-B$（对应位置相减）：
- $(C-B)_{ij}=c_{ij}-b_{ij}$，例如 $(C-B)_{11}={{expr:mget(C,1,1)}}-({{expr:mget(B,1,1)}})={{expr:mget(D,1,1)}}$。
结果为 $C-B={{D}}$（$3\times 2$ 矩阵）。

**步骤 2：** 求 $A^{-1}$。$A=\begin{bmatrix}{{expr:mget(A,1,1)}}&{{expr:mget(A,1,2)}}&{{expr:mget(A,1,3)}}\\{{expr:mget(A,2,1)}}&{{expr:mget(A,2,2)}}&{{expr:mget(A,2,3)}}\\{{expr:mget(A,3,1)}}&{{expr:mget(A,3,2)}}&{{expr:mget(A,3,3)}}\end{bmatrix}$ 为下三角单位矩阵，用初等行变换法 $(A|I)\to(I|A^{-1})$ 得 $A^{-1}={{Inv}}$。

**步骤 3：** $X=A^{-1}(C-B)={{expr:matmul(Inv,D)}}={{X}}$（$3\times 3$ 乘 $3\times 2$ 得 $3\times 2$）。`,
		},
	}
}

func joinBlankPlaceholders(ids []string) string {
	s := ""
	for _, id := range ids {
		s += fmt.Sprintf(` ${{blank:%s}}$`, id)
	}
	return s
}
