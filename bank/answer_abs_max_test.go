package bank

import (
	"fmt"
	"math/big"
	"regexp"
	"testing"

	"github.com/neumathe/la-dsl/dsl"
)

var answerNumRe = regexp.MustCompile(`-?\d+(?:/\d+)?`)

func answerMaxAbs(v interface{}) *big.Int {
	maxAbs := new(big.Int)
	for _, tok := range answerNumRe.FindAllString(fmt.Sprint(v), -1) {
		r, ok := new(big.Rat).SetString(tok)
		if !ok {
			continue
		}
		for _, x := range []*big.Int{new(big.Int).Abs(r.Num()), r.Denom()} {
			if x.Cmp(maxAbs) > 0 {
				maxAbs = x
			}
		}
	}
	return maxAbs
}

// TestAllAnswersWithinAbsMax 每道题多个种子下，答案数值（含分子、分母）绝对值都不超过 AnswerAbsMax。
func TestAllAnswersWithinAbsMax(t *testing.T) {
	limit := big.NewInt(AnswerAbsMax)
	seeds := 200
	if testing.Short() {
		seeds = 30
	}
	for _, k := range AllQuestionKeys {
		for i := 0; i < seeds; i++ {
			seed := fmt.Sprintf("abs-max-%d", i)
			q, err := GenerateBankQuestion(k, seed, "unit-salt")
			if err != nil {
				t.Fatalf("%s seed=%s: %v", k, seed, err)
			}
			for _, f := range q.AnswerFields {
				if m := answerMaxAbs(f.Value); m.Cmp(limit) > 0 {
					t.Errorf("%s seed=%s field %s value %v exceeds %d", k, seed, f.ID, f.Value, AnswerAbsMax)
				}
			}
		}
	}
}

// TestAnswerAbsMaxResampleKeepsSmallSeeds 设上限不应改变首抽已满足上限的实例。
func TestAnswerAbsMaxResampleKeepsSmallSeeds(t *testing.T) {
	p := dsl.Problem{
		ID:      9_000_001,
		Version: "test",
		Title:   "{{A}}",
		Variables: map[string]dsl.Variable{
			"A": {Kind: "matrix", Rows: 3, Cols: 3, Generator: map[string]interface{}{"rule": "range", "min": -9, "max": 9}},
		},
		Derived: map[string]string{"d": "det(A)"},
		Render:  map[string]string{"A": "A"},
		Answer:  dsl.AnswerSchema{FieldDefs: []dsl.AnswerFieldDef{{ID: "x", Expr: "d"}}},
	}
	capped := p
	capped.AnswerAbsMax = 100
	resampled := 0
	for i := 0; i < 200; i++ {
		seed := fmt.Sprintf("s%d", i)
		a, err := dsl.GenerateQuestion(p, seed, "salt")
		if err != nil {
			t.Fatal(err)
		}
		b, err := dsl.GenerateQuestion(capped, seed, "salt")
		if err != nil {
			t.Fatal(err)
		}
		if answerMaxAbs(b.AnswerFields[0].Value).Cmp(big.NewInt(100)) > 0 {
			t.Errorf("seed %s: capped answer %v exceeds 100", seed, b.AnswerFields[0].Value)
		}
		if answerMaxAbs(a.AnswerFields[0].Value).Cmp(big.NewInt(100)) <= 0 {
			if a.Title != b.Title {
				t.Errorf("seed %s: within-limit instance changed: %q vs %q", seed, a.Title, b.Title)
			}
		} else {
			resampled++
		}
	}
	if resampled == 0 {
		t.Fatal("expected some seeds to need resampling")
	}
}
