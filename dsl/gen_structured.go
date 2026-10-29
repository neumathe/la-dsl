package dsl

import (
	"errors"
	"math/rand"
)

// 本文件的生成器用于复现原始题单中依赖特殊结构的题目，使随机化后仍可用同一技巧求解。
// 新规则通过 registerMatrixGenerator 在 init 中注册，genMatrix 优先查此表。

type matrixGenerator func(rng *rand.Rand, v Variable, inst *Instance) (interface{}, error)

var structuredMatrixGenerators = map[string]matrixGenerator{}

func registerMatrixGenerator(rule string, f matrixGenerator) {
	if _, dup := structuredMatrixGenerators[rule]; dup {
		panic("duplicate matrix generator: " + rule)
	}
	structuredMatrixGenerators[rule] = f
}

// exprFunc 自定义表达式函数：args 为未求值的参数文本（已按顶层逗号切分）。
type exprFunc func(inst *Instance, args []string) (interface{}, error)

var structuredExprFuncs = map[string]exprFunc{}

// registerExprFunc 注册形如 name(arg1,arg2,...) 的表达式函数，EvaluateExpression 优先查此表。
func registerExprFunc(name string, f exprFunc) {
	if _, dup := structuredExprFuncs[name]; dup {
		panic("duplicate expr func: " + name)
	}
	structuredExprFuncs[name] = f
}

func init() {
	registerMatrixGenerator("x_blocks", func(rng *rand.Rand, v Variable, _ *Instance) (interface{}, error) {
		return genMatrixXBlocks(rng, v)
	})
	registerMatrixGenerator("gs_integral_3x3", func(rng *rand.Rand, v Variable, _ *Instance) (interface{}, error) {
		return genMatrixGSIntegral3x3(rng, v)
	})
}

func randIn(rng *rand.Rand, min, max int64) int64 {
	if max < min {
		min, max = max, min
	}
	return int64(rng.Intn(int(max-min+1))) + min
}

func randNonzeroIn(rng *rand.Rand, min, max int64) int64 {
	for {
		if x := randIn(rng, min, max); x != 0 {
			return x
		}
	}
}

// genMatrixXBlocks 2k×2k「X 形」矩阵：第 i 行/列与第 n+1-i 行/列构成 2×2 块，其余为 0；
// 行列式等于 k 个块行列式之积（同时置换行与列，符号为正）。
// 配置：min、max（非零元范围，默认 [-9,9]），block_det_max（每块 |det| 上限，默认 9）。
func genMatrixXBlocks(rng *rand.Rand, v Variable) (interface{}, error) {
	n := v.Rows
	if n == 0 || n != v.Cols || n%2 != 0 {
		return nil, errors.New("x_blocks: need even square n×n")
	}
	min := int64(defaultInt(v.Generator, "min", -9))
	max := int64(defaultInt(v.Generator, "max", 9))
	detMax := int64(defaultInt(v.Generator, "block_det_max", 9))
	m := NewMatrixInt(n, n)
	for i := 0; i < n/2; i++ {
		j := n - 1 - i
		for attempt := 0; ; attempt++ {
			if attempt > 500 {
				return nil, errors.New("x_blocks: failed")
			}
			p, q := randNonzeroIn(rng, min, max), randNonzeroIn(rng, min, max)
			r, s := randNonzeroIn(rng, min, max), randNonzeroIn(rng, min, max)
			d := p*s - q*r
			if d == 0 || d > detMax || d < -detMax {
				continue
			}
			m.A[i][i], m.A[i][j], m.A[j][i], m.A[j][j] = p, q, r, s
			break
		}
	}
	return m, nil
}

// genMatrixGSIntegral3x3 3×3，三列 α1,α2,α3 由整数正交组 β1,β2,β3 反推：
// α1=β1，α2=β2+k21β1，α3=β3+k31β1+k32β2，使 Gram–Schmidt 结果恰为整数向量 β。
// 配置：min、max（β1、β2 分量范围，默认 [-3,3]），k_min、k_max（组合系数范围，默认 [-3,3]），
// entry_max（α 分量绝对值上限，默认 20）。
func genMatrixGSIntegral3x3(rng *rand.Rand, v Variable) (interface{}, error) {
	if v.Rows != 3 || v.Cols != 3 {
		return nil, errors.New("gs_integral_3x3: need 3×3")
	}
	min := int64(defaultInt(v.Generator, "min", -3))
	max := int64(defaultInt(v.Generator, "max", 3))
	kmin := int64(defaultInt(v.Generator, "k_min", -3))
	kmax := int64(defaultInt(v.Generator, "k_max", 3))
	entryMax := int64(defaultInt(v.Generator, "entry_max", 20))
	dot := func(x, y [3]int64) int64 { return x[0]*y[0] + x[1]*y[1] + x[2]*y[2] }
	for attempt := 0; attempt < 2000; attempt++ {
		var b1, b2 [3]int64
		for i := 0; i < 3; i++ {
			b1[i], b2[i] = randIn(rng, min, max), randIn(rng, min, max)
		}
		if dot(b1, b1) == 0 || dot(b2, b2) == 0 || dot(b1, b2) != 0 {
			continue
		}
		b3 := [3]int64{b1[1]*b2[2] - b1[2]*b2[1], b1[2]*b2[0] - b1[0]*b2[2], b1[0]*b2[1] - b1[1]*b2[0]}
		g := gcdInt64(gcdInt64(abs64(b3[0]), abs64(b3[1])), abs64(b3[2]))
		if g == 0 {
			continue
		}
		for i := range b3 {
			b3[i] /= g
		}
		k21 := randNonzeroIn(rng, kmin, kmax)
		k31, k32 := randIn(rng, kmin, kmax), randNonzeroIn(rng, kmin, kmax)
		m := NewMatrixInt(3, 3)
		ok := true
		for i := 0; i < 3; i++ {
			col := [3]int64{b1[i], b2[i] + k21*b1[i], b3[i] + k31*b1[i] + k32*b2[i]}
			for j, x := range col {
				if abs64(x) > entryMax {
					ok = false
				}
				m.A[i][j] = x
			}
		}
		if ok {
			return m, nil
		}
	}
	return nil, errors.New("gs_integral_3x3: failed")
}

func abs64(x int64) int64 {
	if x < 0 {
		return -x
	}
	return x
}

func gcdInt64(a, b int64) int64 {
	for b != 0 {
		a, b = b, a%b
	}
	return a
}
