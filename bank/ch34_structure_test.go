package bank

import (
	"fmt"
	"math/big"
	"os"
	"strings"
	"testing"

	"github.com/neumathe/la-dsl/dsl"
)

var ch34Keys = []string{
	"Chapter3_3", "Chapter3_4", "Chapter3_5", "Chapter3_6", "Chapter3_7", "Chapter3_8", "Chapter3_9",
	"Chapter3_10", "Chapter3_11", "Chapter4_1", "Chapter4_2", "Chapter4_3_1", "Chapter4_3_2",
	"Chapter4_3_3", "Chapter4_5_1", "Chapter4_5_2", "Chapter4_7", "Chapter4_8",
}

// LA_DSL_DUMP=1 go test ./bank -run TestCh34Dump -v 打印样例供人工核对。
func TestCh34Dump(t *testing.T) {
	if os.Getenv("LA_DSL_DUMP") == "" {
		t.Skip("set LA_DSL_DUMP=1")
	}
	for _, k := range ch34Keys {
		for _, s := range []string{"d1", "d2"} {
			q, err := GenerateBankQuestion(k, s, "salt")
			if err != nil {
				t.Fatal(k, err)
			}
			e, err := GenerateBankExplanation(k, s, "salt")
			if err != nil {
				t.Fatal(k, err)
			}
			var vals []string
			for _, f := range q.AnswerFields {
				vals = append(vals, fmt.Sprint(f.Value))
			}
			t.Logf("===== %s/%s\nTITLE: %s\nANS: %s\nSOL: %s\n", k, s, q.Title, strings.Join(vals, " | "), e.Solution)
		}
	}
}

// 第 3、4 章：答案全为整数、解析能渲染、标准答案自身判对。
func TestCh34IntegerAnswersAndSelfJudge(t *testing.T) {
	for _, k := range ch34Keys {
		for i := 0; i < 60; i++ {
			seed := fmt.Sprintf("c34-%d", i)
			q, err := GenerateBankQuestion(k, seed, "salt")
			if err != nil {
				t.Fatalf("%s %s: %v", k, seed, err)
			}
			user := map[string]string{}
			for _, f := range q.AnswerFields {
				r, ok := new(big.Rat).SetString(fmt.Sprint(f.Value))
				if !ok || !r.IsInt() {
					t.Fatalf("%s %s: non-integer answer %v", k, seed, f.Value)
				}
				user[f.ID] = dsl.ValueToCanonicalString(f.Value)
			}
			res, err := JudgeBankQuestion(k, seed, "salt", user, nil)
			if err != nil {
				t.Fatalf("%s %s judge: %v", k, seed, err)
			}
			if res.CorrectCount != res.TotalFields {
				t.Fatalf("%s %s: self judge %d/%d", k, seed, res.CorrectCount, res.TotalFields)
			}
			e, err := GenerateBankExplanation(k, seed, "salt")
			if err != nil || strings.Contains(e.Solution, "{{") {
				t.Fatalf("%s %s: explanation err=%v unresolved=%v", k, seed, err, strings.Contains(e.Solution, "{{"))
			}
		}
	}
}

// 3_4、3_5：相关 / 无关两种情况都要出现；3_8、3_9、3_7、4_1：秩不恒为满秩；4_3_x：零度可变。
func TestCh34AnswerVariety(t *testing.T) {
	seen := map[string]map[string]bool{}
	for _, k := range []string{"Chapter3_4", "Chapter3_5", "Chapter3_8", "Chapter3_9", "Chapter3_7", "Chapter4_1", "Chapter4_3_1"} {
		seen[k] = map[string]bool{}
		for i := 0; i < 80; i++ {
			q, err := GenerateBankQuestion(k, fmt.Sprintf("v%d", i), "salt")
			if err != nil {
				t.Fatal(err)
			}
			sig := fmt.Sprint(q.AnswerFields[0].Value)
			if k == "Chapter4_3_1" {
				// 非零向量个数 = 零度
				n := 0
				for g := 0; g < 4; g++ {
					for c := 0; c < 5; c++ {
						if dsl.ValueToCanonicalString(q.AnswerFields[g*5+c].Value) != "0" {
							n++
							break
						}
					}
				}
				sig = fmt.Sprint(n)
			}
			if k == "Chapter3_7" {
				var parts []string
				for _, f := range q.AnswerFields {
					parts = append(parts, fmt.Sprint(f.Value))
				}
				sig = strings.Join(parts, ",")
			}
			seen[k][sig] = true
		}
		if len(seen[k]) < 2 {
			t.Fatalf("%s: answer never varies: %v", k, seen[k])
		}
	}
}

// 4_5_2 基础解系只有一个向量：ξ₂ 填 0 判对，填非零判错；4_3_x 多余向量填 0 判对。
func TestCh34ExtraBlanksZero(t *testing.T) {
	for i := 0; i < 20; i++ {
		seed := fmt.Sprintf("z%d", i)
		q, err := GenerateBankQuestion("Chapter4_5_2", seed, "salt")
		if err != nil {
			t.Fatal(err)
		}
		user := map[string]string{}
		for _, f := range q.AnswerFields {
			user[f.ID] = dsl.ValueToCanonicalString(f.Value)
		}
		for j := 8; j < 12; j++ {
			if user[q.AnswerFields[j].ID] != "0" {
				t.Fatalf("4_5_2 xi2 should be zero, got %v", user[q.AnswerFields[j].ID])
			}
		}
		user[q.AnswerFields[8].ID] = "1"
		res, _ := JudgeBankQuestion("Chapter4_5_2", seed, "salt", user, nil)
		if res.CorrectCount == res.TotalFields {
			t.Fatal("4_5_2: nonzero extra xi2 judged fully correct")
		}
	}
}

// 4_7：特解可取任意一个解（η+ξ 也判对），ξ 允许倍数；错误特解判错。
func TestCh34Chapter4_7Judge(t *testing.T) {
	seed := "j47"
	q, err := GenerateBankQuestion("Chapter4_7", seed, "salt")
	if err != nil {
		t.Fatal(err)
	}
	v := func(i int) int64 {
		r, _ := new(big.Rat).SetString(fmt.Sprint(q.AnswerFields[i].Value))
		return r.Num().Int64()
	}
	user := map[string]string{}
	for i := 0; i < 4; i++ {
		user[q.AnswerFields[i].ID] = fmt.Sprint(v(i) + v(4+i)) // η+ξ
		user[q.AnswerFields[4+i].ID] = fmt.Sprint(-2 * v(4+i))
	}
	res, _ := JudgeBankQuestion("Chapter4_7", seed, "salt", user, nil)
	if res.CorrectCount != res.TotalFields {
		t.Fatalf("4_7 alt answer: %d/%d", res.CorrectCount, res.TotalFields)
	}
	user[q.AnswerFields[0].ID] = fmt.Sprint(v(0) + v(4) + 1)
	res, _ = JudgeBankQuestion("Chapter4_7", seed, "salt", user, nil)
	if res.CorrectCount == res.TotalFields {
		t.Fatal("4_7 wrong particular solution judged correct")
	}
}
