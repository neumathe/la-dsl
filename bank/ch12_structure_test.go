package bank

import (
	"fmt"
	"math/big"
	"testing"

	"github.com/neumathe/la-dsl/dsl"
)

// 第 1、2 章按原始题单结构出题的回归测试：结构特征必须在每个种子下都成立。

func ch12Inst(t *testing.T, key, seed string) (*dsl.Instance, []dsl.AnswerField) {
	t.Helper()
	p, err := BuildProblem(key)
	if err != nil {
		t.Fatal(err)
	}
	inst, err := dsl.InstantiateProblem(p, seed, "salt")
	if err != nil {
		t.Fatalf("%s seed %s: %v", key, seed, err)
	}
	fields, err := dsl.ExtractAnswerWithMeta(p, inst)
	if err != nil {
		t.Fatalf("%s seed %s: %v", key, seed, err)
	}
	return inst, fields
}

func ch12Mat(t *testing.T, inst *dsl.Instance, name string) *dsl.MatrixInt {
	t.Helper()
	m, ok := inst.Vars[name].(*dsl.MatrixInt)
	if !ok {
		t.Fatalf("var %s is %T, want matrix", name, inst.Vars[name])
	}
	return m
}

func ch12Rat(t *testing.T, v interface{}) *big.Rat {
	t.Helper()
	switch x := v.(type) {
	case int64:
		return new(big.Rat).SetInt64(x)
	case *big.Int:
		return new(big.Rat).SetInt(x)
	case *big.Rat:
		return x
	}
	t.Fatalf("unexpected answer type %T", v)
	return nil
}

func TestCh12StructuresMatchOriginal(t *testing.T) {
	for i := 0; i < 200; i++ {
		seed := fmt.Sprintf("seed-%d", i)

		// 1_2：各行是 (a,b,c,b) 的轮换，行和相等
		inst, _ := ch12Inst(t, "Chapter1_2", seed)
		A := ch12Mat(t, inst, "A")
		for r := 1; r < 4; r++ {
			var s0, s int64
			for c := 0; c < 4; c++ {
				s0 += A.A[0][c]
				s += A.A[r][c]
			}
			if s != s0 {
				t.Fatalf("1_2 %s: row sums differ: %v", seed, A.A)
			}
		}

		// 1_3：三对角
		inst, _ = ch12Inst(t, "Chapter1_3", seed)
		A = ch12Mat(t, inst, "A")
		for r := 0; r < 4; r++ {
			for c := 0; c < 4; c++ {
				if (r-c > 1 || c-r > 1) && A.A[r][c] != 0 {
					t.Fatalf("1_3 %s: not tridiagonal: %v", seed, A.A)
				}
			}
		}

		// 1_5：X 形，三个 2×2 块均可逆
		inst, _ = ch12Inst(t, "Chapter1_5", seed)
		A = ch12Mat(t, inst, "A")
		for r := 0; r < 6; r++ {
			for c := 0; c < 6; c++ {
				onX := r == c || r+c == 5
				if onX != (A.A[r][c] != 0) {
					t.Fatalf("1_5 %s: not X pattern: %v", seed, A.A)
				}
			}
		}

		// 1_6：a31=a33=0，a32≠0
		inst, _ = ch12Inst(t, "Chapter1_6", seed)
		A = ch12Mat(t, inst, "A")
		if A.A[2][0] != 0 || A.A[2][2] != 0 || A.A[2][1] == 0 {
			t.Fatalf("1_6 %s: row 3 pattern broken: %v", seed, A.A)
		}

		// 1_7：范德蒙德系数矩阵，答案满足方程组
		inst, fields := ch12Inst(t, "Chapter1_7", seed)
		A = ch12Mat(t, inst, "A")
		b := inst.Vars["b"].(*dsl.VectorInt)
		for c := 0; c < 3; c++ {
			if A.A[0][c] != 1 || A.A[2][c] != A.A[1][c]*A.A[1][c] {
				t.Fatalf("1_7 %s: not Vandermonde: %v", seed, A.A)
			}
		}
		if b.V[0] != 1 || b.V[2] != b.V[1]*b.V[1] {
			t.Fatalf("1_7 %s: rhs not powers: %v", seed, b.V)
		}
		for r := 0; r < 3; r++ {
			sum := new(big.Rat)
			for c := 0; c < 3; c++ {
				sum.Add(sum, new(big.Rat).Mul(new(big.Rat).SetInt64(A.A[r][c]), ch12Rat(t, fields[c].Value)))
			}
			if sum.Cmp(new(big.Rat).SetInt64(b.V[r])) != 0 {
				t.Fatalf("1_7 %s: answer does not solve system", seed)
			}
		}

		// 1_8_1：a31=-a11，代入 λ 后行列式为 0
		inst, _ = ch12Inst(t, "Chapter1_8_1", seed)
		A = ch12Mat(t, inst, "A")
		if A.A[2][0] != -A.A[0][0] || A.A[0][2] != 0 || dsl.BareissDet(A).Sign() != 0 {
			t.Fatalf("1_8_1 %s: structure broken: %v", seed, A.A)
		}

		// 2_2：秩 1，元素全非零，迹非零
		inst, _ = ch12Inst(t, "Chapter2_2", seed)
		A = ch12Mat(t, inst, "A")
		if A.A[0][0]*A.A[1][1] != A.A[0][1]*A.A[1][0] || A.A[0][0]+A.A[1][1] == 0 {
			t.Fatalf("2_2 %s: not rank 1 with nonzero trace: %v", seed, A.A)
		}
		for _, row := range A.A {
			for _, x := range row {
				if x == 0 {
					t.Fatalf("2_2 %s: zero entry: %v", seed, A.A)
				}
			}
		}

		// 2_4_2：diag(a, M)，|a|≥2，答案 (1,1) 为 1/a
		inst, fields = ch12Inst(t, "Chapter2_4_2", seed)
		A = ch12Mat(t, inst, "A")
		for c := 1; c < 4; c++ {
			if A.A[0][c] != 0 || A.A[c][0] != 0 {
				t.Fatalf("2_4_2 %s: not block diagonal: %v", seed, A.A)
			}
		}
		if ch12Rat(t, fields[0].Value).Cmp(big.NewRat(1, A.A[0][0])) != 0 {
			t.Fatalf("2_4_2 %s: (1,1) of inverse != 1/a", seed)
		}

		// 2_6：第 1 行为 (a,0,0)，|B|=27|A|/|A+E|
		inst, fields = ch12Inst(t, "Chapter2_6", seed)
		A = ch12Mat(t, inst, "A")
		if A.A[0][1] != 0 || A.A[0][2] != 0 {
			t.Fatalf("2_6 %s: first row not (a,0,0): %v", seed, A.A)
		}
		ApE := dsl.NewMatrixInt(3, 3)
		for r := 0; r < 3; r++ {
			copy(ApE.A[r], A.A[r])
			ApE.A[r][r]++
		}
		want := new(big.Rat).SetFrac(new(big.Int).Mul(big.NewInt(27), dsl.BareissDet(A)), dsl.BareissDet(ApE))
		if ch12Rat(t, fields[0].Value).Cmp(want) != 0 {
			t.Fatalf("2_6 %s: |B| mismatch", seed)
		}
	}
}
