package bank

import (
	"fmt"
	"math/big"
	"strconv"
	"testing"

	"github.com/neumathe/la-dsl/dsl"
)

// 第 7 章：随机化后仍保持原题结构（整数坐标、det=1 基、P 为初等矩阵乘积、指定秩），
// 且首次抽取即满足答案上限（不依赖兜底重抽）。
func TestChapter7StructurePreserved(t *testing.T) {
	const seeds = 200
	for _, tc := range []struct {
		key   string
		check func(t *testing.T, inst *dsl.Instance)
	}{
		{"Chapter7_5_1", func(t *testing.T, inst *dsl.Instance) { requireRank(t, inst, "A", 2) }},
		{"Chapter7_5_2", func(t *testing.T, inst *dsl.Instance) { requireRank(t, inst, "A", 3) }},
		{"Chapter7_7", func(t *testing.T, inst *dsl.Instance) { requireRank(t, inst, "MT", 3) }},
		{"Chapter7_4", func(t *testing.T, inst *dsl.Instance) { requireDetOne(t, inst, "B") }},
		{"Chapter7_8", func(t *testing.T, inst *dsl.Instance) { requireDetOne(t, inst, "B") }},
		{"Chapter7_9", func(t *testing.T, inst *dsl.Instance) {
			P := inst.Vars["P"].(*dsl.MatrixInt)
			if P.A[0][2] != P.A[0][1]*P.A[1][2] || P.A[0][1] == 0 || P.A[1][2] == 0 {
				t.Fatalf("P not E12(a)E23(b): %v", P.A)
			}
		}},
		{"Chapter7_3", func(t *testing.T, inst *dsl.Instance) { requireUpperTriangular(t, inst, "B") }},
		{"Chapter7_10", func(t *testing.T, inst *dsl.Instance) { requireUpperTriangular(t, inst, "B") }},
	} {
		p, err := BuildProblem(tc.key)
		if err != nil {
			t.Fatal(err)
		}
		raw := p
		raw.AnswerAbsMax = 0
		for i := 0; i < seeds; i++ {
			seed := fmt.Sprintf("ch7-%d", i)
			inst, err := dsl.InstantiateProblem(raw, seed, "salt")
			if err != nil {
				t.Fatalf("%s %s: %v", tc.key, seed, err)
			}
			tc.check(t, inst)
			fields, err := dsl.ExtractAnswerWithMeta(raw, inst)
			if err != nil {
				t.Fatalf("%s %s: %v", tc.key, seed, err)
			}
			for _, f := range fields {
				r, ok := new(big.Rat).SetString(dsl.ValueToCanonicalString(f.Value))
				if !ok || !r.IsInt() || new(big.Int).Abs(r.Num()).Cmp(big.NewInt(AnswerAbsMax)) > 0 {
					t.Fatalf("%s %s: answer %s=%v not a small integer", tc.key, seed, f.ID, f.Value)
				}
			}
		}
	}
}

func requireRank(t *testing.T, inst *dsl.Instance, name string, want int) {
	t.Helper()
	got, err := dsl.EvaluateExpression("rank("+name+")", inst)
	if err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(got) != strconv.Itoa(want) {
		t.Fatalf("rank(%s)=%v, want %d: %v", name, got, want, inst.Vars[name])
	}
}

func requireDetOne(t *testing.T, inst *dsl.Instance, name string) {
	t.Helper()
	m := inst.Vars[name].(*dsl.MatrixInt)
	if d := dsl.BareissDet(m); d.CmpAbs(big.NewInt(1)) != 0 {
		t.Fatalf("|det %s|=%v, want 1: %v", name, d, m.A)
	}
}

func requireUpperTriangular(t *testing.T, inst *dsl.Instance, name string) {
	t.Helper()
	m := inst.Vars[name].(*dsl.MatrixInt)
	for i := range m.A {
		if m.A[i][i] == 0 {
			t.Fatalf("%s has zero diagonal: %v", name, m.A)
		}
		for j := 0; j < i; j++ {
			if m.A[i][j] != 0 {
				t.Fatalf("%s not upper triangular: %v", name, m.A)
			}
		}
	}
}

// 7_5_2 改回维数+基题型（5 空）；7_7 按比例判分：正确答案（含整体倍数）判对，错误答案判错。
func TestChapter7JudgeRoundTrip(t *testing.T) {
	for _, key := range []string{"Chapter7_5_1", "Chapter7_5_2", "Chapter7_7", "Chapter7_3", "Chapter7_4", "Chapter7_8", "Chapter7_9", "Chapter7_10"} {
		seed := "ch7-judge"
		g, err := GenerateBankQuestion(key, seed, "salt")
		if err != nil {
			t.Fatal(err)
		}
		if key == "Chapter7_5_2" && len(g.AnswerFields) != 5 {
			t.Fatalf("Chapter7_5_2 fields=%d, want 5", len(g.AnswerFields))
		}
		right := map[string]string{}
		wrong := map[string]string{}
		for i, f := range g.AnswerFields {
			s := dsl.ValueToCanonicalString(f.Value)
			right[f.ID] = s
			wrong[f.ID] = s
			if i == 0 {
				n, _ := strconv.ParseInt(s, 10, 64)
				wrong[f.ID] = strconv.FormatInt(n+1, 10)
			}
		}
		if key == "Chapter7_7" {
			for _, f := range g.AnswerFields {
				n, _ := strconv.ParseInt(dsl.ValueToCanonicalString(f.Value), 10, 64)
				right[f.ID] = strconv.FormatInt(-2*n, 10)
			}
		}
		res, err := JudgeBankQuestion(key, seed, "salt", right, nil)
		if err != nil {
			t.Fatal(err)
		}
		if !res.AllCorrect {
			t.Fatalf("%s: correct answer judged wrong: %+v", key, res.Fields)
		}
		res, err = JudgeBankQuestion(key, seed, "salt", wrong, nil)
		if err != nil {
			t.Fatal(err)
		}
		if res.AllCorrect {
			t.Fatalf("%s: wrong answer judged correct", key)
		}
	}
}
