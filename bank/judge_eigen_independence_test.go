package bank

import (
	"fmt"
	"testing"
)

// TestEigenPairRejectsDependentColumns 重特征值时两列填同一特征向量（或其倍数）应判错。
func TestEigenPairRejectsDependentColumns(t *testing.T) {
	key := "Chapter6_3"
	ids := BlankIDs(key, 12)
	for i := 0; i < 30; i++ {
		seed := fmt.Sprintf("dep%d", i)
		inst, g := ch56Inst(t, key, seed)
		Q := ch56Mat(t, inst, "_sym_eigen_Q")
		lams := []int64{inst.Vars["_sym_eigen_lambda1"].(int64), inst.Vars["_sym_eigen_lambda2"].(int64), inst.Vars["_sym_eigen_lambda3"].(int64)}
		c1, c2 := 0, 1
		if lams[1] == lams[2] {
			c1, c2 = 1, 2
		}
		ans := ch56RefAnswers(g)
		for r := 0; r < 3; r++ {
			ans[ids[3+r*3+c2]] = fmt.Sprint(-2 * Q.A[r][c1])
		}
		if res := ch56Judge(t, key, seed, ans); res.AllCorrect {
			t.Fatalf("%s %s: dependent eigenvectors judged correct", key, seed)
		}
	}
}

// TestChapter5_7RejectsDegenerateP 5_7：P 的第 1、3 列（二重特征值 a）须非零且线性无关；
// 二者互换或取特征子空间内的其它基仍判对。
func TestChapter5_7RejectsDegenerateP(t *testing.T) {
	key := "Chapter5_7"
	ids := BlankIDs(key, 12)
	cell := func(r, c int) string { return ids[3+(r-1)*3+(c-1)] }
	for i := 0; i < 30; i++ {
		seed := fmt.Sprintf("p57-%d", i)
		inst, g := ch56Inst(t, key, seed)
		P := ch56Mat(t, inst, "_ch56_P")
		ref := ch56RefAnswers(g)
		with := func(col1, col3 []int64) map[string]string {
			ans := map[string]string{}
			for id, v := range ref {
				ans[id] = v
			}
			for r := 1; r <= 3; r++ {
				ans[cell(r, 1)] = fmt.Sprint(col1[r-1])
				ans[cell(r, 3)] = fmt.Sprint(col3[r-1])
			}
			return ans
		}
		p1, p3 := ch56Col(P, 0), ch56Col(P, 2)
		comb := make([]int64, 3)
		for r := range comb {
			comb[r] = p1[r] - 2*p3[r]
		}
		if !ch56Judge(t, key, seed, with(p3, comb)).AllCorrect {
			t.Fatalf("%s: equivalent eigenspace basis judged wrong", seed)
		}
		if ch56Judge(t, key, seed, with(p1, []int64{0, 0, 0})).AllCorrect {
			t.Fatalf("%s: zero column judged correct", seed)
		}
		dup := []int64{-p1[0], -p1[1], -p1[2]}
		if ch56Judge(t, key, seed, with(p1, dup)).AllCorrect {
			t.Fatalf("%s: dependent columns judged correct", seed)
		}
	}
}
