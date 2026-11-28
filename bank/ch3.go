package bank

import (
	"fmt"

	"github.com/neumathe/la-dsl/dsl"
)

func buildChapter3_5() dsl.Problem {
	k := "Chapter3_5"
	id := BlankIDs(k, 1)[0]
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title:   fmt.Sprintf(`已知向量组 $\alpha_1,\alpha_2,\alpha_3$ 线性无关，则向量组 $\beta_1={{b1}}$，$\beta_2={{b2}}$，$\beta_3={{b3}}$ 的线性相关性是（线性相关填 1，线性无关填 0）：{{blank:%s}}`, id),
		Variables: map[string]dsl.Variable{
			// 与原题一致：抽象向量组，只给组合系数；K 的第 j 列为 β_j 关于 α 的系数，一半概率 |K|=0。
			"K": {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{"rule": "ch34_dep_coin_cols", "min": -6, "max": 6, "k_min": -3, "k_max": 3, "entry_max": 20}},
		},
		Derived: map[string]string{
			"flag": "dep3(K)",
			"b1":   `ch34_combo(K,1,\alpha)`,
			"b2":   `ch34_combo(K,2,\alpha)`,
			"b3":   `ch34_combo(K,3,\alpha)`,
		},
		Render: map[string]string{"b1": "b1", "b2": "b2", "b3": "b3"},
		Answer: dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{{ID: id, Expr: "flag"}}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 把 $\beta_j$ 的组合系数按列排成矩阵 $K$，则 $(\beta_1,\beta_2,\beta_3)=(\alpha_1,\alpha_2,\alpha_3)K$。由于 $\alpha_1,\alpha_2,\alpha_3$ 线性无关，$(\beta_1,\beta_2,\beta_3)x=0 \iff Kx=0$，所以 $\beta$ 组线性相关当且仅当 $|K|=0$，无需知道 $\alpha$ 的具体分量。

**步骤 1：** 系数矩阵（第 $j$ 列为 $\beta_j$ 的系数）
$$K={{K}}$$

**步骤 2：** 计算 $|K|={{expr:det(K)}}$。

**步骤 3：** $|K|$ 为 0 则 $\beta_1,\beta_2,\beta_3$ 线性相关，否则线性无关。

**答案：** 填 {{flag}}（1=线性相关，0=线性无关）。`,
		},
	}
}

func buildChapter3_4() dsl.Problem {
	k := "Chapter3_4"
	id := BlankIDs(k, 1)[0]
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title:   fmt.Sprintf(`向量组 ${{cols}}$ 的线性相关性为（线性相关填 1，线性无关填 0）：{{blank:%s}}`, id),
		Variables: map[string]dsl.Variable{
			// 与原题一致：一半概率 α_3 = k_1α_1 + k_2α_2（整系数），否则线性无关。
			"M": {Kind: "matrix", Rows: 4, Cols: 3, Generator: map[string]interface{}{"rule": "ch34_dep_coin_cols", "min": -5, "max": 5, "k_min": -3, "k_max": 3, "entry_max": 30}},
		},
		Derived: map[string]string{"flag": "dep_cols(M)", "cols": `ch34_cols_title(M,\alpha)`},
		Render:  map[string]string{"cols": "cols"},
		Answer:  dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{{ID: id, Expr: "flag"}}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 三个向量线性相关 $\iff$ 以它们为列的矩阵秩小于 3。由于 $\alpha_1,\alpha_2$ 显然不成比例，只需检验 $\alpha_3$ 能否写成 $k_1\alpha_1+k_2\alpha_2$：用前两个分量解出 $k_1,k_2$，再代入其余分量验证。

**步骤 1：** 以 $\alpha_1,\alpha_2,\alpha_3$ 为列作矩阵
$$M={{M}}$$

**步骤 2：** 设 $\alpha_3=k_1\alpha_1+k_2\alpha_2$，由前两个分量列方程解出 $k_1,k_2$，再检查第 3、4 个分量是否同样成立；等价地，对 $M$ 做初等行变换得 $\mathrm{rank}(M)={{expr:rank(M)}}$。

**步骤 3：** $\mathrm{rank}(M)<3$ 则线性相关（填 1），$\mathrm{rank}(M)=3$ 则线性无关（填 0）。

**答案：** 填 {{flag}}。`,
		},
	}
}

func buildChapter3_8() dsl.Problem {
	k := "Chapter3_8"
	id := BlankIDs(k, 1)[0]
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title:   fmt.Sprintf(`向量组 ${{cols}}$ 的秩 $R\{\alpha_1,\alpha_2,\alpha_3,\alpha_4\}=$ {{blank:%s}}`, id),
		Variables: map[string]dsl.Variable{
			// 与原题一致：A=L·U 构造，秩为 2 或 3；α_i^T 为 A 的第 i 行。
			"A": {Kind: "matrix", Rows: 4, Cols: 4, Generator: map[string]interface{}{"rule": "ch34_rank_r_lu", "rank_set": []interface{}{2, 3}, "pivot_unit": false, "u_min": -4, "u_max": 4, "l_min": -2, "l_max": 2, "entry_max": 20, "echelon_var": "U", "no_parallel": true, "l_first_nonzero": true}},
		},
		Derived: map[string]string{"r": "rank(A)", "At": "transpose(A)", "cols": `ch34_cols_title(At,\alpha)`, "Ue": "smmul(1,U)"},
		Render:  map[string]string{"cols": "cols"},
		Answer:  dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{{ID: id, Expr: "r"}}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 向量组的秩等于以它们为行（或列）构成的矩阵的秩；初等行变换不改变秩，化成行阶梯形后数非零行即可。

**步骤 1：** 以 $\alpha_1^T,\ldots,\alpha_4^T$ 为行构成矩阵
$$A={{A}}$$

**步骤 2：** 用第 1 行消去下面各行的首元，再用新的第 2 行继续消元（各步倍数都是整数），得到行阶梯形
$$A\to{{Ue}}$$

**步骤 3：** 非零行有 {{r}} 行，故 $R\{\alpha_1,\alpha_2,\alpha_3,\alpha_4\}={{r}}$。`,
		},
	}
}

func buildChapter3_9() dsl.Problem {
	k := "Chapter3_9"
	id := BlankIDs(k, 1)[0]
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title:   fmt.Sprintf(`已知矩阵 $A={{A}}$，则 $A$ 的秩 $R(A)=$ {{blank:%s}}`, id),
		Variables: map[string]dsl.Variable{
			// 与原题一致：A=L·U 构造，秩为 2 或 3，消元倍数为整数。
			"A": {Kind: "matrix", Rows: 4, Cols: 4, Generator: map[string]interface{}{"rule": "ch34_rank_r_lu", "rank_set": []interface{}{2, 3}, "pivot_unit": false, "u_min": -5, "u_max": 5, "l_min": -3, "l_max": 3, "entry_max": 30, "echelon_var": "U", "no_parallel": true, "l_first_nonzero": true}},
		},
		Derived: map[string]string{"r": "rank(A)", "Ue": "smmul(1,U)"},
		Render:  map[string]string{"A": "A"},
		Answer:  dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{{ID: id, Expr: "r"}}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 初等行变换不改变矩阵的秩；化为行阶梯形后，非零行的个数就是秩。本题各行都是前几行的整数倍组合加上新的行，消元时倍数都是整数。

**步骤 1：** $A={{A}}$。

**步骤 2：** 用第 1 行消去下面各行的首元，再用新的第 2 行继续消元，得到行阶梯形
$$A\to{{Ue}}$$

**步骤 3：** 非零行有 {{r}} 行，故 $R(A)={{r}}$。`,
		},
	}
}

func buildChapter3_10() dsl.Problem {
	k := "Chapter3_10"
	id := BlankIDs(k, 1)[0]
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title:   fmt.Sprintf(`设矩阵 $A=(\alpha_1,\alpha_2,\alpha_3)$，$B=({{c1}},\;{{c2}},\;{{c3}})$，其中 $\alpha_1,\alpha_2,\alpha_3$ 都是 3 维列向量，且 $|A|={{detA}}$，则 $|B|=$ {{blank:%s}}`, id),
		Variables: map[string]dsl.Variable{
			// 与原题一致：只给 |A|，不给 A；C 的第 1 行为 (c,0,0)，|C|=c·|2×2 块|。
			"detA": {Kind: "scalar", Generator: map[string]interface{}{"rule": "from_set", "set": []interface{}{-5, -4, -3, -2, -1, 1, 2, 3, 4, 5}}},
			"C":    {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{"rule": "ch34_block_lower_3x3", "c_max": 3, "min": -6, "max": 6, "block_det_max": 50}},
		},
		Derived: map[string]string{
			"detC": "det(C)",
			"detB": "scmul(detA,detC)",
			"c1":   `ch34_combo(C,1,\alpha)`,
			"c2":   `ch34_combo(C,2,\alpha)`,
			"c3":   `ch34_combo(C,3,\alpha)`,
		},
		Render: map[string]string{"detA": "detA", "c1": "c1", "c2": "c2", "c3": "c3"},
		Answer: dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{{ID: id, Expr: "detB"}}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** $B$ 的每一列都是 $\alpha_1,\alpha_2,\alpha_3$ 的线性组合，把组合系数按列排成 $C$，则 $B=AC$，于是 $|B|=|A|\cdot|C|$，不需要知道 $A$ 本身。

**步骤 1：** 组合系数矩阵（第 $j$ 列为 $B$ 第 $j$ 列的系数）
$$C={{C}}$$

**步骤 2：** $C$ 的第 1 行只有第一个元素非零，按第 1 行展开：
$$|C|=({{expr:mget(C,1,1)}})\times\begin{vmatrix}{{expr:mget(C,2,2)}}&{{expr:mget(C,2,3)}}\\{{expr:mget(C,3,2)}}&{{expr:mget(C,3,3)}}\end{vmatrix}={{detC}}$$

**步骤 3：** $|B|=|A|\cdot|C|=({{detA}})\times({{detC}})={{detB}}$。`,
		},
	}
}

func buildChapter3_1() dsl.Problem {
	k := "Chapter3_1"
	ids := BlankIDs(k, 4)
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`设 $\alpha_1,\alpha_2,\alpha_3$ 为 $M={{M}}$ 的三列（$\alpha_i$ 取 $M$ 的第 $i$ 列），求 $-2\alpha_1-2\alpha_2-3\alpha_3$ 的坐标分量：%s`,
			joinBlankPlaceholders(ids)),
		Variables: map[string]dsl.Variable{
			"M": {Kind: "matrix", Rows: 4, Cols: 3, Generator: map[string]interface{}{"rule": "range", "min": -4, "max": 4}},
			"c": {Kind: "vector", Size: 3, Fixed: []interface{}{-2, -2, -3}},
		},
		Derived: map[string]string{"v": "M * c"},
		Render:  map[string]string{"M": "M"},
		Answer: dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{
			{ID: ids[0], Expr: "v[1]"}, {ID: ids[1], Expr: "v[2]"}, {ID: ids[2], Expr: "v[3]"}, {ID: ids[3], Expr: "v[4]"},
		}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 向量的线性组合 $-2\alpha_1-2\alpha_2-3\alpha_3$ 等于矩阵 $M$ 乘以系数向量 $(-2,-2,-3)^T$。

**步骤 1：** $\alpha_1,\alpha_2,\alpha_3$ 为 $M$ 的三列：
$$\alpha_1=\begin{bmatrix}{{expr:mget(M,1,1)}}\\{{expr:mget(M,2,1)}}\\{{expr:mget(M,3,1)}}\\{{expr:mget(M,4,1)}}\end{bmatrix},\quad \alpha_2=\begin{bmatrix}{{expr:mget(M,1,2)}}\\{{expr:mget(M,2,2)}}\\{{expr:mget(M,3,2)}}\\{{expr:mget(M,4,2)}}\end{bmatrix},\quad \alpha_3=\begin{bmatrix}{{expr:mget(M,1,3)}}\\{{expr:mget(M,2,3)}}\\{{expr:mget(M,3,3)}}\\{{expr:mget(M,4,3)}}\end{bmatrix}$$

**步骤 2：** 系数向量 $v=(-2,-2,-3)^T={{c}}$。

**步骤 3：** 计算 $Mv$：
- 第 1 分量：$(-2)\times({{expr:mget(M,1,1)}})+(-2)\times({{expr:mget(M,1,2)}})+(-3)\times({{expr:mget(M,1,3)}})$
- 第 2 分量：$(-2)\times({{expr:mget(M,2,1)}})+(-2)\times({{expr:mget(M,2,2)}})+(-3)\times({{expr:mget(M,2,3)}})$
- 第 3 分量：$(-2)\times({{expr:mget(M,3,1)}})+(-2)\times({{expr:mget(M,3,2)}})+(-3)\times({{expr:mget(M,3,3)}})$
- 第 4 分量：$(-2)\times({{expr:mget(M,4,1)}})+(-2)\times({{expr:mget(M,4,2)}})+(-3)\times({{expr:mget(M,4,3)}})$

**步骤 4：** 结果为 $v={{v}}$。

**答案：** 四个分量依次为 {{Chapter3_1_1}}, {{Chapter3_1_2}}, {{Chapter3_1_3}}, {{Chapter3_1_4}}。`,
		},
	}
}

func buildChapter3_2() dsl.Problem {
	k := "Chapter3_2"
	ids := BlankIDs(k, 4)
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`设 $\alpha_1,\alpha_2,\alpha_3$ 为 $M={{M}}$ 的三列（$\alpha_i$ 取 $M$ 的第 $i$ 列），求满足 $4(\alpha-\alpha_1)+3(\alpha+\alpha_2)=4\alpha+4\alpha_3$ 的 $\alpha$（填写各分量）：%s`,
			joinBlankPlaceholders(ids)),
		Variables: map[string]dsl.Variable{
			"M": {Kind: "matrix", Rows: 4, Cols: 3, Generator: map[string]interface{}{"rule": "from_set", "set": []interface{}{-9, -6, -3, 0, 3, 6, 9}}},
			"c": {Kind: "vector", Size: 3, Fixed: []interface{}{4, -3, 4}},
		},
		Derived: map[string]string{"v3": "M * c", "alpha": "vecdiv(v3,3)"},
		Render:  map[string]string{"M": "M"},
		Answer: dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{
			{ID: ids[0], Expr: "alpha[1]"}, {ID: ids[1], Expr: "alpha[2]"}, {ID: ids[2], Expr: "alpha[3]"}, {ID: ids[3], Expr: "alpha[4]"},
		}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 从向量方程化简出 $\alpha$ 的表达式，再用矩阵乘法计算。

**步骤 1：** 化简方程 $4(\alpha-\alpha_1)+3(\alpha+\alpha_2)=4\alpha+4\alpha_3$：

展开得 $4\alpha-4\alpha_1+3\alpha+3\alpha_2=4\alpha+4\alpha_3$

合并得 $7\alpha-4\alpha_1+3\alpha_2=4\alpha+4\alpha_3$

移项得 $3\alpha=4\alpha_1-3\alpha_2+4\alpha_3$

故 $\alpha=\dfrac{1}{3}(4\alpha_1-3\alpha_2+4\alpha_3)$。

**步骤 2：** $\alpha_1,\alpha_2,\alpha_3$ 为 $M=\begin{bmatrix}{{expr:mget(M,1,1)}}&{{expr:mget(M,1,2)}}&{{expr:mget(M,1,3)}}\\{{expr:mget(M,2,1)}}&{{expr:mget(M,2,2)}}&{{expr:mget(M,2,3)}}\\{{expr:mget(M,3,1)}}&{{expr:mget(M,3,2)}}&{{expr:mget(M,3,3)}}\\{{expr:mget(M,4,1)}}&{{expr:mget(M,4,2)}}&{{expr:mget(M,4,3)}}\end{bmatrix}$ 的三列。

先计算 $M\cdot(4,-3,4)^T$：
- 第 1 分量：$4\times({{expr:mget(M,1,1)}})+(-3)\times({{expr:mget(M,1,2)}})+4\times({{expr:mget(M,1,3)}})$
- 第 2 分量：$4\times({{expr:mget(M,2,1)}})+(-3)\times({{expr:mget(M,2,2)}})+4\times({{expr:mget(M,2,3)}})$
- 第 3 分量：$4\times({{expr:mget(M,3,1)}})+(-3)\times({{expr:mget(M,3,2)}})+4\times({{expr:mget(M,3,3)}})$
- 第 4 分量：$4\times({{expr:mget(M,4,1)}})+(-3)\times({{expr:mget(M,4,2)}})+4\times({{expr:mget(M,4,3)}})$

**步骤 3：** 得 $M\cdot(4,-3,4)^T={{v3}}$，故 $\alpha=\dfrac{1}{3}{{v3}}={{alpha}}$。

**答案：** 四个分量依次为 {{Chapter3_2_1}}, {{Chapter3_2_2}}, {{Chapter3_2_3}}, {{Chapter3_2_4}}。`,
		},
	}
}

func buildChapter3_6() dsl.Problem {
	k := "Chapter3_6"
	ids := BlankIDs(k, 3)
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`已知向量 $\beta={{b}}$ 可由向量组 ${{cols}}$ 线性表示，则表达式为 $\beta=k_1\alpha_1+k_2\alpha_2+k_3\alpha_3$，依次填写 $k_1,k_2,k_3$：%s`,
			joinBlankPlaceholders(ids)),
		Variables: map[string]dsl.Variable{
			// 与原题一致：先定整数系数 c，再算 β=Mc；M 为一般可逆矩阵（非三角）。
			"M": {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{"rule": "full_rank", "min": -4, "max": 4}},
			"c": {Kind: "vector", Size: 3, Generator: map[string]interface{}{"rule": "range", "min": -5, "max": 5}},
		},
		Derived: map[string]string{"b": "M * c", "cols": `ch34_cols_title(M,\alpha)`},
		Render:  map[string]string{"b": "b", "cols": "cols"},
		Answer: dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{
			{ID: ids[0], Expr: "c[1]"}, {ID: ids[1], Expr: "c[2]"}, {ID: ids[2], Expr: "c[3]"},
		}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 设 $\beta=k_1\alpha_1+k_2\alpha_2+k_3\alpha_3$，即解方程组 $Mk=\beta$（$M$ 的列为 $\alpha_1,\alpha_2,\alpha_3$）。$|M|={{expr:det(M)}}\neq0$，解唯一；对增广矩阵 $(M\,|\,\beta)$ 做初等行变换即可，本题的系数是整数。

**步骤 1：** 增广矩阵 $(M\,|\,\beta)$，其中 $M={{M}}$，$\beta={{b}}$。

**步骤 2：** 消元化为行最简形，读出唯一解 $k={{c}}$。

**步骤 3（验算）：** $({{expr:c[1]}})\alpha_1+({{expr:c[2]}})\alpha_2+({{expr:c[3]}})\alpha_3={{b}}=\beta$。

**答案：** $k_1={{expr:c[1]}},\;k_2={{expr:c[2]}},\;k_3={{expr:c[3]}}$。`,
		},
	}
}

func buildChapter3_7() dsl.Problem {
	k := "Chapter3_7"
	ids := BlankIDs(k, 4)
	j := &dsl.AnswerJudgeSpec{Kind: "sorted_basis_columns", BasisGroup: "bc", MatrixVar: "A", Ncols: 4}
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`向量组 ${{cols}}$ 的一个极大线性无关组为 $\alpha_{i_1},\alpha_{i_2},\ldots$，从左到右由小到大填写下标（多余的空填 0）：%s`,
			joinBlankPlaceholders(ids)),
		Variables: map[string]dsl.Variable{
			// 与原题一致：A=L·U 构造，秩 2 或 3，主元列随机（含第 1 列），行最简形为整数。
			"A": {Kind: "matrix", Rows: 4, Cols: 4, Generator: map[string]interface{}{"rule": "ch34_rank_r_lu", "rank_set": []interface{}{2, 3}, "pivot_unit": true, "u_min": -3, "u_max": 3, "l_min": -2, "l_max": 2, "entry_max": 20, "l_first_nonzero": true, "no_parallel": true}},
		},
		Derived: map[string]string{"piv": "basis_cols(A)", "R": "ch34_rref_int(A)", "cols": `ch34_cols_title(A,\alpha)`},
		Render:  map[string]string{"cols": "cols"},
		Answer: dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{
			{ID: ids[0], Expr: "piv[1]", Judge: j},
			{ID: ids[1], Expr: "piv[2]", Judge: j},
			{ID: ids[2], Expr: "piv[3]", Judge: j},
			{ID: ids[3], Expr: "piv[4]", Judge: j},
		}},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 以 $\alpha_1,\ldots,\alpha_4$ 为列作矩阵 $A$，初等行变换不改变列之间的线性关系；化成行最简形后，主元所在的列就是一个极大线性无关组，非主元列的元素直接给出它们由主元列表示的系数。

**步骤 1：** $A=(\alpha_1,\alpha_2,\alpha_3,\alpha_4)={{A}}$。

**步骤 2：** 初等行变换化为行最简形
$$A\to{{R}}$$
$\mathrm{rank}(A)={{expr:rank(A)}}$。

**步骤 3：** 主元列下标为 {{expr:piv[1]}}, {{expr:piv[2]}}, {{expr:piv[3]}}, {{expr:piv[4]}}（0 表示多余的空），对应向量即为一个极大线性无关组（答案不唯一，任何一组 {{expr:rank(A)}} 个线性无关的向量都正确）。`,
		},
	}
}

func buildChapter3_3() dsl.Problem {
	k := "Chapter3_3"
	ids := BlankIDs(k, 9)
	fds := make([]dsl.AnswerFieldDef, 0, 9)
	for col := 1; col <= 3; col++ {
		jb := &dsl.AnswerJudgeSpec{Kind: "rational_line", LineGroup: fmt.Sprintf("b%d", col)}
		for row := 1; row <= 3; row++ {
			idx := (col-1)*3 + row - 1
			fds = append(fds, dsl.AnswerFieldDef{
				ID:    ids[idx],
				Expr:  fmt.Sprintf("gs_comp(V,%d,%d)", col, row),
				Judge: jb,
			})
		}
	}
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`用 Schmidt 正交化方法将向量组 ${{cols}}$ 正交化（不单位化），所得的正交向量组为 $\beta_1,\beta_2,\beta_3$，依次填写各分量（每个向量允许整体乘以非零数不影响判分）：%s`,
			joinBlankPlaceholders(ids)),
		Variables: map[string]dsl.Variable{
			// 与原题一致：由整数正交组反推 α，正交化系数与结果 β 均为整数。
			"V": {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{"rule": "gs_integral_3x3", "min": -3, "max": 3, "k_min": -3, "k_max": 3, "entry_max": 20}},
		},
		Derived: map[string]string{"cols": `ch34_cols_title(V,\alpha)`},
		Render:  map[string]string{"cols": "cols"},
		Answer:  dsl.AnswerSchema{FieldDefs: fds},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 按 Schmidt 正交化公式
$$\beta_1=\alpha_1,\quad \beta_2=\alpha_2-\frac{\langle\alpha_2,\beta_1\rangle}{\langle\beta_1,\beta_1\rangle}\beta_1,\quad \beta_3=\alpha_3-\frac{\langle\alpha_3,\beta_1\rangle}{\langle\beta_1,\beta_1\rangle}\beta_1-\frac{\langle\alpha_3,\beta_2\rangle}{\langle\beta_2,\beta_2\rangle}\beta_2$$
本题数据的投影系数都是整数，计算时可以先算出系数再做整数倍的减法。

**步骤 1：** $\beta_1=\alpha_1=({{expr:gs_comp(V,1,1)}},{{expr:gs_comp(V,1,2)}},{{expr:gs_comp(V,1,3)}})^T$，$\langle\beta_1,\beta_1\rangle=({{expr:gs_comp(V,1,1)}})^2+({{expr:gs_comp(V,1,2)}})^2+({{expr:gs_comp(V,1,3)}})^2$。

**步骤 2：** 投影系数 $\dfrac{\langle\alpha_2,\beta_1\rangle}{\langle\beta_1,\beta_1\rangle}={{expr:ch34_gs_coef(V,2,1)}}$，故
$$\beta_2=\alpha_2-({{expr:ch34_gs_coef(V,2,1)}})\beta_1=({{expr:gs_comp(V,2,1)}},{{expr:gs_comp(V,2,2)}},{{expr:gs_comp(V,2,3)}})^T$$

**步骤 3：** 投影系数 $\dfrac{\langle\alpha_3,\beta_1\rangle}{\langle\beta_1,\beta_1\rangle}={{expr:ch34_gs_coef(V,3,1)}}$，$\dfrac{\langle\alpha_3,\beta_2\rangle}{\langle\beta_2,\beta_2\rangle}={{expr:ch34_gs_coef(V,3,2)}}$，故
$$\beta_3=\alpha_3-({{expr:ch34_gs_coef(V,3,1)}})\beta_1-({{expr:ch34_gs_coef(V,3,2)}})\beta_2=({{expr:gs_comp(V,3,1)}},{{expr:gs_comp(V,3,2)}},{{expr:gs_comp(V,3,3)}})^T$$

**步骤 4（验算）：** $\beta_1,\beta_2,\beta_3$ 两两内积为 0。`,
		},
	}
}

func buildChapter3_11() dsl.Problem {
	k := "Chapter3_11"
	ids := BlankIDs(k, 24)
	// (3)(4) 联合判分：任选一组合法的极大无关组，并用它正确表示其余向量即判对。
	jr := &dsl.AnswerJudgeSpec{Kind: "basis_representation", BasisGroup: "rep311", MatrixVar: "V", Ncols: 4}
	fds := []dsl.AnswerFieldDef{
		{ID: ids[0], Expr: "rank(V)"},
		{ID: ids[1], Expr: "ranklt(V,4)"},
		{ID: ids[2], Expr: "piv[1]", Judge: jr},
		{ID: ids[3], Expr: "piv[2]", Judge: jr},
		{ID: ids[4], Expr: "piv[3]", Judge: jr},
		{ID: ids[5], Expr: "piv[4]", Judge: jr},
		{ID: ids[6], Expr: "lhs4", Judge: jr},
		{ID: ids[7], Expr: "vcoef123(V,4,1)", Judge: jr},
		{ID: ids[8], Expr: "one1", Judge: jr},
		{ID: ids[9], Expr: "vcoef123(V,4,2)", Judge: jr},
		{ID: ids[10], Expr: "two2", Judge: jr},
		{ID: ids[11], Expr: "vcoef123(V,4,3)", Judge: jr},
		{ID: ids[12], Expr: "thr3", Judge: jr},
		{ID: ids[13], Expr: "zero()", Judge: jr},
		{ID: ids[14], Expr: "zero()", Judge: jr},
	}
	for i := 15; i < 24; i++ {
		fds = append(fds, dsl.AnswerFieldDef{ID: ids[i], Expr: "zero()", Judge: jr})
	}
	return dsl.Problem{
		ID:      ProblemID(k),
		Version: "bank-v1",
		Title: fmt.Sprintf(
			`已知 ${{cols}}$，求：(1) 向量组的秩；(2) 线性相关性（相关填 1，无关填 0）；(3) 一个极大线性无关组的下标（由小到大，共 4 格，不足补 0）；(4) 将其余向量用此极大无关组线性表示，按「被表示向量下标，系数，下标，系数，下标，…」的顺序填写，如 $\alpha_4=2\alpha_1-\alpha_3$ 填 4, 2, 1, -1, 3（多余的空填 0）：%s`,
			joinBlankPlaceholders(ids)),
		Variables: map[string]dsl.Variable{
			"V":    {Kind: "matrix", Rows: 4, Cols: 4, Generator: map[string]interface{}{"rule": "rank334_last_dep", "min": -4, "max": 4}},
			"lhs4": {Kind: "scalar", Fixed: 4},
			"one1": {Kind: "scalar", Fixed: 1},
			"two2": {Kind: "scalar", Fixed: 2},
			"thr3": {Kind: "scalar", Fixed: 3},
		},
		Derived: map[string]string{"piv": "basis_cols(V)", "cols": `ch34_cols_title(V,\alpha)`},
		Render:  map[string]string{"cols": "cols"},
		Answer:  dsl.AnswerSchema{FieldDefs: fds},
		Meta: map[string]interface{}{
			"solution_zh": `**解题思路：** 本题综合运用矩阵的秩、向量组的线性相关性、极大线性无关组、线性表示四个核心概念。

**步骤 1 — 求秩：** $V=\begin{bmatrix}{{expr:mget(V,1,1)}}&{{expr:mget(V,1,2)}}&{{expr:mget(V,1,3)}}&{{expr:mget(V,1,4)}}\\{{expr:mget(V,2,1)}}&{{expr:mget(V,2,2)}}&{{expr:mget(V,2,3)}}&{{expr:mget(V,2,4)}}\\{{expr:mget(V,3,1)}}&{{expr:mget(V,3,2)}}&{{expr:mget(V,3,3)}}&{{expr:mget(V,3,4)}}\\{{expr:mget(V,4,1)}}&{{expr:mget(V,4,2)}}&{{expr:mget(V,4,3)}}&{{expr:mget(V,4,4)}}\end{bmatrix}$，对 $V$ 做初等行变换化为行阶梯形，得 $\mathrm{rank}(V)={{expr:rank(V)}}$。

**步骤 2 — 判定相关性：** 因为 $\mathrm{rank}(V)={{expr:rank(V)}}<4$（列数），所以 $\alpha_1,\alpha_2,\alpha_3,\alpha_4$ 线性相关（填 {{Chapter3_11_2}}，即 1=相关）。

**步骤 3 — 极大无关组：** 对 $V$ 做行变换找主元列，极大无关组列下标为 {{Chapter3_11_3}}, {{Chapter3_11_4}}, {{Chapter3_11_5}}, {{Chapter3_11_6}}（下标 0 表示该位置无对应主元）。

**步骤 4 — 线性表示：** $\alpha_4$ 可由极大无关组 $\alpha_1,\alpha_2,\alpha_3$ 线性表示。第 7 空填被表示向量的下标（即 4），随后第 8、10、12 空依次为 $\alpha_1,\alpha_2,\alpha_3$ 的表示系数，第 9、11、13 空依次为对应的列标 1、2、3，于是
$$\alpha_4=({{Chapter3_11_8}})\alpha_1+({{Chapter3_11_10}})\alpha_2+({{Chapter3_11_12}})\alpha_3$$

**答案汇总：**
- 第 1 空（秩）：{{Chapter3_11_1}}
- 第 2 空（相关性）：{{Chapter3_11_2}}
- 第 3-6 空（极大无关组下标）：{{Chapter3_11_3}}, {{Chapter3_11_4}}, {{Chapter3_11_5}}, {{Chapter3_11_6}}
- 第 7 空（被表示向量下标）：{{Chapter3_11_7}}
- 第 8-13 空（系数与列标交替）：系数 {{Chapter3_11_8}}（列 {{Chapter3_11_9}}）、系数 {{Chapter3_11_10}}（列 {{Chapter3_11_11}}）、系数 {{Chapter3_11_12}}（列 {{Chapter3_11_13}}），即 $\alpha_4=({{Chapter3_11_8}})\alpha_1+({{Chapter3_11_10}})\alpha_2+({{Chapter3_11_12}})\alpha_3$
- 第 14-24 空：其余位置填 0。`,
		},
	}
}
