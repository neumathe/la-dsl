package bank

import (
	"fmt"
	"math/big"
	"testing"

	"github.com/neumathe/la-dsl/dsl"
)

// 第 5、6 章：题目结构与原题一致、判分接受等价答案。

const ch56Salt = "ch56-test-salt"

func ch56Inst(t *testing.T, key, seed string) (*dsl.Instance, *dsl.GeneratedQuestion) {
	t.Helper()
	p, err := BuildProblem(key)
	if err != nil {
		t.Fatal(err)
	}
	inst, err := dsl.InstantiateProblem(p, seed, ch56Salt)
	if err != nil {
		t.Fatalf("%s %s: %v", key, seed, err)
	}
	g, err := dsl.GenerateQuestionFromInstance(p, inst)
	if err != nil {
		t.Fatalf("%s %s: %v", key, seed, err)
	}
	return inst, g
}

func ch56RefAnswers(g *dsl.GeneratedQuestion) map[string]string {
	m := map[string]string{}
	for _, f := range g.AnswerFields {
		m[f.ID] = dsl.ValueToCanonicalString(f.Value)
	}
	return m
}

func ch56Judge(t *testing.T, key, seed string, ans map[string]string) *dsl.JudgeResult {
	t.Helper()
	res, err := JudgeBankQuestion(key, seed, ch56Salt, ans, nil)
	if err != nil {
		t.Fatal(err)
	}
	return res
}

func ch56Mat(t *testing.T, inst *dsl.Instance, name string) *dsl.MatrixInt {
	t.Helper()
	m, ok := inst.Vars[name].(*dsl.MatrixInt)
	if !ok {
		t.Fatalf("var %s missing (%T)", name, inst.Vars[name])
	}
	return m
}

func ch56IsDiagonal(m *dsl.MatrixInt) bool {
	for i := 0; i < m.R; i++ {
		for j := 0; j < m.C; j++ {
			if i != j && m.A[i][j] != 0 {
				return false
			}
		}
	}
	return true
}

func ch56MatVec(m *dsl.MatrixInt, v []int64) []int64 {
	out := make([]int64, m.R)
	for i := 0; i < m.R; i++ {
		for j := 0; j < m.C; j++ {
			out[i] += m.A[i][j] * v[j]
		}
	}
	return out
}

func ch56Col(m *dsl.MatrixInt, j int) []int64 {
	v := make([]int64, m.R)
	for i := range v {
		v[i] = m.A[i][j]
	}
	return v
}

// 对称阵题（5_8、6_3）：S 非对角、有二重特征值、Q 列为两两正交的特征向量。
func TestCh56RepeatedEigenStructure(t *testing.T) {
	for _, key := range []string{"Chapter5_8", "Chapter6_3"} {
		for i := 0; i < 200; i++ {
			seed := fmt.Sprintf("s%d", i)
			inst, _ := ch56Inst(t, key, seed)
			S := ch56Mat(t, inst, "S")
			Q := ch56Mat(t, inst, "_sym_eigen_Q")
			if ch56IsDiagonal(S) {
				t.Fatalf("%s %s: S is diagonal", key, seed)
			}
			lams := []int64{inst.Vars["_sym_eigen_lambda1"].(int64), inst.Vars["_sym_eigen_lambda2"].(int64), inst.Vars["_sym_eigen_lambda3"].(int64)}
			if !(lams[0] == lams[1] || lams[1] == lams[2]) || lams[0] > lams[1] || lams[1] > lams[2] {
				t.Fatalf("%s %s: eigenvalues %v not sorted with a repeated one", key, seed, lams)
			}
			for c := 0; c < 3; c++ {
				v := ch56Col(Q, c)
				Sv := ch56MatVec(S, v)
				for r := range v {
					if Sv[r] != lams[c]*v[r] {
						t.Fatalf("%s %s: column %d not eigenvector", key, seed, c+1)
					}
				}
				for c2 := c + 1; c2 < 3; c2++ {
					w := ch56Col(Q, c2)
					if v[0]*w[0]+v[1]*w[1]+v[2]*w[2] != 0 {
						t.Fatalf("%s %s: columns %d,%d not orthogonal", key, seed, c+1, c2+1)
					}
				}
			}
		}
	}
}

// 重特征值时，特征空间内的其它向量（两列的线性组合）也应判对；错误向量判错。
func TestCh56RepeatedEigenJudgeAlternatives(t *testing.T) {
	// 6_3：前 3 空为 λ，后 9 空为按行填写的 Q。
	for _, cs := range []struct{ key string }{{"Chapter6_3"}} {
		for i := 0; i < 30; i++ {
			seed := fmt.Sprintf("j%d", i)
			inst, g := ch56Inst(t, cs.key, seed)
			ref := ch56RefAnswers(g)
			if res := ch56Judge(t, cs.key, seed, ref); !res.AllCorrect {
				t.Fatalf("%s %s: reference answer judged wrong: %+v", cs.key, seed, res.Fields)
			}
			Q := ch56Mat(t, inst, "_sym_eigen_Q")
			lams := []int64{inst.Vars["_sym_eigen_lambda1"].(int64), inst.Vars["_sym_eigen_lambda2"].(int64), inst.Vars["_sym_eigen_lambda3"].(int64)}
			// 找到二重特征值的两列 c1,c2，用 (c1+2·c2, c1-c2) 替换，并把单特征值列乘 -3。
			c1, c2, cs1 := 0, 1, 2
			if lams[1] == lams[2] {
				c1, c2, cs1 = 1, 2, 0
			}
			alt := dsl.NewMatrixInt(3, 3)
			for r := 0; r < 3; r++ {
				alt.A[r][c1] = Q.A[r][c1] + 2*Q.A[r][c2]
				alt.A[r][c2] = Q.A[r][c1] - Q.A[r][c2]
				alt.A[r][cs1] = -3 * Q.A[r][cs1]
			}
			ids := BlankIDs(cs.key, 12)
			ans := map[string]string{}
			for k := 0; k < 3; k++ {
				ans[ids[k]] = fmt.Sprint(lams[k])
			}
			for r := 0; r < 3; r++ {
				for c := 0; c < 3; c++ {
					ans[ids[3+r*3+c]] = fmt.Sprint(alt.A[r][c])
				}
			}
			if res := ch56Judge(t, cs.key, seed, ans); !res.AllCorrect {
				t.Fatalf("%s %s: equivalent eigenvectors judged wrong: %+v", cs.key, seed, res.Fields)
			}
			// 错误：把单特征值列换成重特征值列。
			for r := 0; r < 3; r++ {
				ans[ids[3+r*3+cs1]] = fmt.Sprint(Q.A[r][c1])
			}
			if res := ch56Judge(t, cs.key, seed, ans); res.AllCorrect {
				t.Fatalf("%s %s: wrong eigenvector judged correct", cs.key, seed)
			}
		}
	}
}

// 5_8：α 与 Q 部分用二重特征空间内的其它向量也应判对。
func TestCh56Chapter5_8JudgeAlternatives(t *testing.T) {
	key := "Chapter5_8"
	for i := 0; i < 30; i++ {
		seed := fmt.Sprintf("j%d", i)
		inst, g := ch56Inst(t, key, seed)
		if res := ch56Judge(t, key, seed, ch56RefAnswers(g)); !res.AllCorrect {
			t.Fatalf("%s: reference judged wrong: %+v", seed, res.Fields)
		}
		Q := ch56Mat(t, inst, "_sym_eigen_Q")
		lams := []int64{inst.Vars["_sym_eigen_lambda1"].(int64), inst.Vars["_sym_eigen_lambda2"].(int64), inst.Vars["_sym_eigen_lambda3"].(int64)}
		c1, c2 := 0, 1
		if lams[1] == lams[2] {
			c1, c2 = 1, 2
		}
		alt := dsl.NewMatrixInt(3, 3)
		for r := 0; r < 3; r++ {
			for c := 0; c < 3; c++ {
				alt.A[r][c] = 2 * Q.A[r][c]
			}
			alt.A[r][c1] = Q.A[r][c1] + Q.A[r][c2]
			alt.A[r][c2] = Q.A[r][c1] - 3*Q.A[r][c2]
		}
		ids := BlankIDs(key, 24)
		ans := ch56RefAnswers(g)
		for c := 0; c < 3; c++ {
			for r := 0; r < 3; r++ {
				ans[ids[3+c*3+r]] = fmt.Sprint(alt.A[r][c])  // α_c 第 r 分量
				ans[ids[12+r*3+c]] = fmt.Sprint(alt.A[r][c]) // Q 第 r 行第 c 列
			}
		}
		if res := ch56Judge(t, key, seed, ans); !res.AllCorrect {
			t.Fatalf("%s: equivalent answer judged wrong: %+v", seed, res.Fields)
		}
	}
}

// 5_7：A 与 diag(a,b,a) 相似、各元非零；P 的等价写法判对，错误写法判错。
func TestCh56Chapter5_7(t *testing.T) {
	key := "Chapter5_7"
	ids := BlankIDs(key, 12)
	for i := 0; i < 100; i++ {
		seed := fmt.Sprintf("s%d", i)
		inst, g := ch56Inst(t, key, seed)
		A := ch56Mat(t, inst, "A")
		P := ch56Mat(t, inst, "_ch56_P")
		a, b := inst.Vars["_ch56_a"].(int64), inst.Vars["_ch56_b"].(int64)
		lam := []int64{a, b, a}
		for c := 0; c < 3; c++ {
			v := ch56Col(P, c)
			Av := ch56MatVec(A, v)
			for r := range v {
				if Av[r] != lam[c]*v[r] {
					t.Fatalf("%s: P column %d not eigenvector", seed, c+1)
				}
			}
		}
		for r := 0; r < 3; r++ {
			for c := 0; c < 3; c++ {
				if A.A[r][c] == 0 {
					t.Fatalf("%s: A has zero entry", seed)
				}
			}
		}
		// x,y 可由 R(A-aE)=1 推出：第 2 行 = k·第 1 行。
		k := new(big.Rat).SetFrac64(A.A[1][1]-a, A.A[0][1])
		if new(big.Rat).Mul(k, big.NewRat(A.A[0][0]-a, 1)).Cmp(big.NewRat(A.A[1][0], 1)) != 0 ||
			new(big.Rat).Mul(k, big.NewRat(A.A[0][2], 1)).Cmp(big.NewRat(A.A[1][2], 1)) != 0 {
			t.Fatalf("%s: x,y not determined by rank-1 rows", seed)
		}
		if i >= 30 {
			continue
		}
		ref := ch56RefAnswers(g)
		if res := ch56Judge(t, key, seed, ref); !res.AllCorrect {
			t.Fatalf("%s: reference judged wrong: %+v", seed, res.Fields)
		}
		// 等价：第 1、3 列换成 (p1+p3, p1-2p3)，第 2 列乘 -2。
		ans := ch56RefAnswers(g)
		for r := 0; r < 3; r++ {
			ans[ids[3+r*3]] = fmt.Sprint(P.A[r][0] + P.A[r][2])
			ans[ids[3+r*3+1]] = fmt.Sprint(-2 * P.A[r][1])
			ans[ids[3+r*3+2]] = fmt.Sprint(P.A[r][0] - 2*P.A[r][2])
		}
		if res := ch56Judge(t, key, seed, ans); !res.AllCorrect {
			t.Fatalf("%s: equivalent P judged wrong: %+v", seed, res.Fields)
		}
		// 错误：第 1 列填成 b 的特征向量。
		for r := 0; r < 3; r++ {
			ans[ids[3+r*3]] = fmt.Sprint(P.A[r][1])
		}
		if res := ch56Judge(t, key, seed, ans); res.AllCorrect {
			t.Fatalf("%s: wrong P judged correct", seed)
		}
		// 错误：x 填错。
		bad := ch56RefAnswers(g)
		bad[ids[0]] = fmt.Sprint(A.A[1][0] + 1)
		if res := ch56Judge(t, key, seed, bad); res.AllCorrect {
			t.Fatalf("%s: wrong x judged correct", seed)
		}
	}
}

// 6_6：P 每一列独立缩放仍判对（列分组）；行缩放判错。
func TestCh56Chapter6_6(t *testing.T) {
	key := "Chapter6_6"
	ids := BlankIDs(key, 10)
	sawZero := false
	for i := 0; i < 200; i++ {
		seed := fmt.Sprintf("s%d", i)
		inst, g := ch56Inst(t, key, seed)
		Sbase := ch56Mat(t, inst, "S")
		S := dsl.NewMatrixInt(3, 3)
		for r := 0; r < 3; r++ {
			copy(S.A[r], Sbase.A[r])
		}
		S.A[2][2] = inst.Vars["_param_t_val"].(int64)
		if ch56IsDiagonal(S) {
			t.Fatalf("%s: S diagonal", seed)
		}
		Q := ch56Mat(t, inst, "_param_Q")
		for c := 0; c < 3; c++ {
			l := inst.Vars[fmt.Sprintf("_param_lambda%d", c+1)].(int64)
			if l == 0 {
				sawZero = true
			}
			v := ch56Col(Q, c)
			Sv := ch56MatVec(S, v)
			for r := range v {
				if Sv[r] != l*v[r] {
					t.Fatalf("%s: column %d not eigenvector", seed, c+1)
				}
			}
		}
		if i >= 30 {
			continue
		}
		if res := ch56Judge(t, key, seed, ch56RefAnswers(g)); !res.AllCorrect {
			t.Fatalf("%s: reference judged wrong: %+v", seed, res.Fields)
		}
		ans := ch56RefAnswers(g)
		scale := []int64{2, -1, 3}
		for r := 0; r < 3; r++ {
			for c := 0; c < 3; c++ {
				ans[ids[1+r*3+c]] = fmt.Sprint(scale[c] * Q.A[r][c])
			}
		}
		if res := ch56Judge(t, key, seed, ans); !res.AllCorrect {
			t.Fatalf("%s: column-scaled P judged wrong: %+v", seed, res.Fields)
		}
		// 只把第 1 行乘 2（破坏特征向量）应判错。
		bad := ch56RefAnswers(g)
		for c := 0; c < 3; c++ {
			bad[ids[1+c]] = fmt.Sprint(2 * Q.A[0][c])
		}
		if res := ch56Judge(t, key, seed, bad); res.AllCorrect {
			t.Fatalf("%s: row-scaled P judged correct", seed)
		}
	}
	if !sawZero {
		t.Fatal("6_6: zero eigenvalue never generated (原题含 0 特征值)")
	}
}

// 6_1_x：S 非对角，正定/负定/不定三种情形都会出现；6_4、6_5 构造正确。
func TestCh56QuadraticForms(t *testing.T) {
	for _, key := range []string{"Chapter6_1_1", "Chapter6_1_2", "Chapter6_1_3"} {
		codes := map[string]int{}
		for i := 0; i < 300; i++ {
			seed := fmt.Sprintf("s%d", i)
			inst, g := ch56Inst(t, key, seed)
			if S := ch56Mat(t, inst, "S"); ch56IsDiagonal(S) {
				t.Fatalf("%s %s: S diagonal", key, seed)
			}
			codes[dsl.ValueToCanonicalString(g.AnswerFields[9].Value)]++
		}
		if len(codes) != 3 {
			t.Fatalf("%s: definiteness codes %v, want all three", key, codes)
		}
		for c, n := range codes {
			if n < 50 {
				t.Fatalf("%s: code %s only %d/300", key, c, n)
			}
		}
	}
	for i := 0; i < 100; i++ {
		seed := fmt.Sprintf("s%d", i)
		inst, g := ch56Inst(t, "Chapter6_4", seed)
		S := ch56Mat(t, inst, "S")
		C := ch56Mat(t, inst, "_ch56_C")
		d := []int64{inst.Vars["_ch56_d1"].(int64), inst.Vars["_ch56_d2"].(int64), inst.Vars["_ch56_d3"].(int64)}
		// CᵀSC = diag(d)
		for r := 0; r < 3; r++ {
			for c := 0; c < 3; c++ {
				var s int64
				for p := 0; p < 3; p++ {
					for q := 0; q < 3; q++ {
						s += C.A[p][r] * S.A[p][q] * C.A[q][c]
					}
				}
				want := int64(0)
				if r == c {
					want = d[r]
				}
				if s != want {
					t.Fatalf("6_4 %s: CᵀSC != diag(d)", seed)
				}
			}
		}
		pos := 0
		for _, x := range d {
			if x > 0 {
				pos++
			}
		}
		if pos == 0 || pos == 3 {
			t.Fatalf("6_4 %s: not indefinite %v", seed, d)
		}
		if i < 20 {
			if res := ch56Judge(t, "Chapter6_4", seed, ch56RefAnswers(g)); !res.AllCorrect {
				t.Fatalf("6_4 %s: reference judged wrong", seed)
			}
		}
	}
	for i := 0; i < 100; i++ {
		seed := fmt.Sprintf("s%d", i)
		inst, g := ch56Inst(t, "Chapter6_5", seed)
		lower, ok := g.AnswerFields[0].Value.(*big.Rat)
		if !ok || !lower.IsInt() {
			t.Fatalf("6_5 %s: lower bound %v not integer", seed, g.AnswerFields[0].Value)
		}
		// det(S(t)) 在 t=lower 时为 0，t=lower+1 时 >0，且 Δ1,Δ2>0。
		Sb := ch56Mat(t, inst, "S")
		l := lower.Num().Int64()
		det := func(t33 int64) int64 {
			a := Sb.A
			return a[0][0]*(a[1][1]*t33-a[1][2]*a[2][1]) - a[0][1]*(a[1][0]*t33-a[1][2]*a[2][0]) + a[0][2]*(a[1][0]*a[2][1]-a[1][1]*a[2][0])
		}
		if det(l) != 0 || det(l+1) <= 0 || Sb.A[0][0] <= 0 || Sb.A[0][0]*Sb.A[1][1]-Sb.A[0][1]*Sb.A[0][1] <= 0 {
			t.Fatalf("6_5 %s: bound %d inconsistent", seed, l)
		}
	}
}

// 6_2：A 非对角；三种情形都出现。5_6：M 一般（非三角）。5_3：|∏f(λ)|≤1000。
func TestCh56Misc(t *testing.T) {
	seen := map[string]int{}
	for i := 0; i < 300; i++ {
		seed := fmt.Sprintf("s%d", i)
		inst, g := ch56Inst(t, "Chapter6_2", seed)
		if ch56IsDiagonal(ch56Mat(t, inst, "A")) {
			t.Fatalf("6_2 %s: A diagonal", seed)
		}
		seen[fmt.Sprint(g.AnswerFields[0].Value, g.AnswerFields[1].Value)]++
	}
	for _, k := range []string{"1 1", "0 1", "0 0"} {
		if seen[k] < 50 {
			t.Fatalf("6_2: scenario %q only %d/300 (%v)", k, seen[k], seen)
		}
	}
	for i := 0; i < 200; i++ {
		seed := fmt.Sprintf("s%d", i)
		inst, _ := ch56Inst(t, "Chapter5_6", seed)
		M := ch56Mat(t, inst, "M")
		if M.A[1][0] == 0 && M.A[2][0] == 0 {
			t.Fatalf("5_6 %s: α1 is e1 multiple", seed)
		}
	}
	for i := 0; i < 300; i++ {
		seed := fmt.Sprintf("s%d", i)
		_, g := ch56Inst(t, "Chapter5_3", seed)
		r, ok := g.AnswerFields[3].Value.(*big.Int)
		if ok && new(big.Int).Abs(r).Cmp(big.NewInt(1000)) > 0 {
			t.Fatalf("5_3 %s: |f(A)| = %v > 1000", seed, r)
		}
		if i < 20 {
			// A* 特征值任意顺序判对。
			ans := ch56RefAnswers(g)
			ids := BlankIDs("Chapter5_3", 4)
			ans[ids[0]], ans[ids[2]] = ans[ids[2]], ans[ids[0]]
			if res := ch56Judge(t, "Chapter5_3", seed, ans); !res.AllCorrect {
				t.Fatalf("5_3 %s: permuted μ judged wrong", seed)
			}
		}
	}
}
