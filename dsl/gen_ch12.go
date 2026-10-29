package dsl

import (
	"errors"
	"fmt"
	"math/big"
	"math/rand"
	"strings"
)

// 第 1、2 章专用生成器：按原始题单的构造方式出题，并在生成阶段把答案控制在 ch12AnswerMax 以内，
// 使绝大多数实例无需触发全局兜底重抽。生成器把解析要用的中间量以 "c12_" 前缀写入 inst.Vars。

const ch12AnswerMax = 1000

func init() {
	registerMatrixGenerator("ch12_cyclic_abcb", genCh12CyclicABCB)
	registerMatrixGenerator("ch12_tridiag_lu", genCh12TridiagLU)
	registerMatrixGenerator("ch12_equidiag_small", genCh12EquidiagSmall)
	registerMatrixGenerator("ch12_cofactor24_sparse", genCh12Cofactor24Sparse)
	registerMatrixGenerator("ch12_vandermonde3", genCh12Vandermonde3)
	registerMatrixGenerator("ch12_lambda_two_cells", genCh12LambdaTwoCells)
	registerMatrixGenerator("ch12_rank1_trace", genCh12Rank1Trace)
	registerMatrixGenerator("ch12_blockdiag_1_3", genCh12BlockDiag13)
	registerMatrixGenerator("ch12_ab_kab", genCh12ABkAB)

	registerExprFunc("c12_tex", exprCh12Tex)
	registerExprFunc("c12_invq", exprCh12InvQ)
	registerExprFunc("c12_invq_tex", exprCh12InvQTex)
	registerExprFunc("c12_lambda2_cases", exprCh12Lambda2Cases)
	registerExprFunc("c12_det2", exprCh12Det2)
}

func c12SetInts(inst *Instance, kv map[string]int64) {
	for k, v := range kv {
		inst.Vars[k] = v
	}
}

func c12AbsLE(x *big.Int, max int64) bool {
	return new(big.Int).Abs(x).Cmp(big.NewInt(max)) <= 0
}

func c12RatWithin(r *big.Rat, max int64) bool {
	return c12AbsLE(r.Num(), max) && c12AbsLE(r.Denom(), max)
}

// ch12_cyclic_abcb：4×4，行为 (a,b,c,b) 的轮换，各行和均为 a+2b+c；
// det=-(a-c)^2(a+c-2b)(a+c+2b)，要求 0<|det|≤1000。配置 min、max（默认 [1,9]）。
func genCh12CyclicABCB(rng *rand.Rand, v Variable, inst *Instance) (interface{}, error) {
	if v.Rows != 4 || v.Cols != 4 {
		return nil, errors.New("ch12_cyclic_abcb: need 4×4")
	}
	min := int64(defaultInt(v.Generator, "min", 1))
	max := int64(defaultInt(v.Generator, "max", 9))
	for attempt := 0; attempt < 2000; attempt++ {
		a, b, c := randIn(rng, min, max), randIn(rng, min, max), randIn(rng, min, max)
		d := -(a - c) * (a - c) * (a + c - 2*b) * (a + c + 2*b)
		if d == 0 || abs64(d) > ch12AnswerMax {
			continue
		}
		m := NewMatrixInt(4, 4)
		rows := [][]int64{{a, b, c, b}, {b, c, b, a}, {c, b, a, b}, {b, a, b, c}}
		for i := range rows {
			copy(m.A[i], rows[i])
		}
		c12SetInts(inst, map[string]int64{"c12_a": a, "c12_b": b, "c12_c": c, "c12_s": a + 2*b + c,
			"c12_ac": a - c, "c12_ca": c - a, "c12_t": a + c - 2*b, "c12_ac2": (a - c) * (a - c)})
		return m, nil
	}
	return nil, errors.New("ch12_cyclic_abcb: failed")
}

// ch12_tridiag_lu：4×4 三对角 A=LU，L 为单位下双对角（倍数 l2,l3,l4），U 为上双对角（对角 d1..d4，超对角 s1..s3）。
// 依次 r_i - l_i r_{i-1} 即化为上三角，det=d1d2d3d4，要求 |det|≤1000。
// 配置：d_max（|d_i| 上限，默认 6），s_max（默认 3），l_max（默认 4），entry_max（A 元素上限，默认 40）。
func genCh12TridiagLU(rng *rand.Rand, v Variable, inst *Instance) (interface{}, error) {
	if v.Rows != 4 || v.Cols != 4 {
		return nil, errors.New("ch12_tridiag_lu: need 4×4")
	}
	dMax := int64(defaultInt(v.Generator, "d_max", 6))
	sMax := int64(defaultInt(v.Generator, "s_max", 3))
	lMax := int64(defaultInt(v.Generator, "l_max", 4))
	entryMax := int64(defaultInt(v.Generator, "entry_max", 40))
	for attempt := 0; attempt < 2000; attempt++ {
		var d [4]int64
		var s, l [3]int64
		prod := int64(1)
		for i := range d {
			d[i] = randNonzeroIn(rng, -dMax, dMax)
			prod *= d[i]
		}
		if abs64(prod) > ch12AnswerMax {
			continue
		}
		for i := range s {
			s[i] = randNonzeroIn(rng, -sMax, sMax)
			l[i] = randNonzeroIn(rng, -lMax, lMax)
		}
		m := NewMatrixInt(4, 4)
		for i := 0; i < 4; i++ {
			m.A[i][i] = d[i]
			if i < 3 {
				m.A[i][i+1] = s[i]
			}
			if i > 0 {
				m.A[i][i-1] = l[i-1] * d[i-1]
				m.A[i][i] += l[i-1] * s[i-1]
			}
		}
		ok := true
		for i := 0; i < 4; i++ {
			for j := 0; j < 4; j++ {
				if abs64(m.A[i][j]) > entryMax {
					ok = false
				}
			}
		}
		if !ok {
			continue
		}
		c12SetInts(inst, map[string]int64{
			"c12_d1": d[0], "c12_d2": d[1], "c12_d3": d[2], "c12_d4": d[3],
			"c12_l2": l[0], "c12_l3": l[1], "c12_l4": l[2],
		})
		return m, nil
	}
	return nil, errors.New("ch12_tridiag_lu: failed")
}

// ch12_equidiag_small：n×n 主对角全 a、其余全 b，D=(a-b)^{n-1}(a+(n-1)b)。
// b 取 [-b_max,b_max]\{0}，a-b 取 {±1,±2}，要求 0<|D|≤1000。配置 b_max（默认 3）。
func genCh12EquidiagSmall(rng *rand.Rand, v Variable, inst *Instance) (interface{}, error) {
	n := v.Rows
	if n < 2 || v.Cols != n {
		return nil, errors.New("ch12_equidiag_small: need square n×n")
	}
	bMax := int64(defaultInt(v.Generator, "b_max", 3))
	diffs := []int64{-2, -1, 1, 2}
	for attempt := 0; attempt < 500; attempt++ {
		b := randNonzeroIn(rng, -bMax, bMax)
		dd := diffs[rng.Intn(len(diffs))]
		a := b + dd
		det := a + int64(n-1)*b
		for i := 1; i < n; i++ {
			det *= dd
		}
		if det == 0 || abs64(det) > ch12AnswerMax {
			continue
		}
		m := NewMatrixInt(n, n)
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				if i == j {
					m.A[i][j] = a
				} else {
					m.A[i][j] = b
				}
			}
		}
		return m, nil
	}
	return nil, errors.New("ch12_equidiag_small: failed")
}

// ch12_cofactor24_sparse：4×4 随机整数矩阵，且 a31=a33=0、a32≠0、a34≠0。
// 删去第 2 行第 4 列后余子式中出现 (0,a32,0) 行，A24=a32(a11a43-a13a41)，要求 A24≠0。配置 min、max（默认 [-5,5]）。
func genCh12Cofactor24Sparse(rng *rand.Rand, v Variable, inst *Instance) (interface{}, error) {
	if v.Rows != 4 || v.Cols != 4 {
		return nil, errors.New("ch12_cofactor24_sparse: need 4×4")
	}
	min := int64(defaultInt(v.Generator, "min", -5))
	max := int64(defaultInt(v.Generator, "max", 5))
	for attempt := 0; attempt < 500; attempt++ {
		m := NewMatrixInt(4, 4)
		for i := 0; i < 4; i++ {
			for j := 0; j < 4; j++ {
				m.A[i][j] = randIn(rng, min, max)
			}
		}
		m.A[2][0], m.A[2][2] = 0, 0
		m.A[2][1] = randNonzeroIn(rng, min, max)
		m.A[2][3] = randNonzeroIn(rng, min, max)
		minor := m.A[0][0]*m.A[3][2] - m.A[0][2]*m.A[3][0]
		if minor == 0 {
			continue
		}
		c12SetInts(inst, map[string]int64{"c12_m2": minor, "c12_a24": m.A[2][1] * minor})
		return m, nil
	}
	return nil, errors.New("ch12_cofactor24_sparse: failed")
}

// ch12_vandermonde3：3×3 范德蒙德系数矩阵，第 i 行为 (p^{i-1}, q^{i-1}, r^{i-1})，
// 右端 b=(1,t,t^2) 写入 inst.Vars["b"]。D 与 D_j 都是范德蒙德行列式，x_j=D_j/D 写入 c12_x1..c12_x3。
// 配置：node_min、node_max（节点范围，默认 [-3,3]），t_min、t_max（默认 [-6,8]）。
func genCh12Vandermonde3(rng *rand.Rand, v Variable, inst *Instance) (interface{}, error) {
	if v.Rows != 3 || v.Cols != 3 {
		return nil, errors.New("ch12_vandermonde3: need 3×3")
	}
	nmin := int64(defaultInt(v.Generator, "node_min", -3))
	nmax := int64(defaultInt(v.Generator, "node_max", 3))
	tmin := int64(defaultInt(v.Generator, "t_min", -6))
	tmax := int64(defaultInt(v.Generator, "t_max", 8))
	for attempt := 0; attempt < 500; attempt++ {
		p, q, r, t := randIn(rng, nmin, nmax), randIn(rng, nmin, nmax), randIn(rng, nmin, nmax), randIn(rng, tmin, tmax)
		if p == q || p == r || q == r || t == p || t == q || t == r {
			continue
		}
		D := (q - p) * (r - p) * (r - q)
		D1 := (q - t) * (r - t) * (r - q)
		D2 := (t - p) * (r - p) * (r - t)
		D3 := (q - p) * (t - p) * (t - q)
		xs := []*big.Rat{big.NewRat(D1, D), big.NewRat(D2, D), big.NewRat(D3, D)}
		ok := true
		for _, x := range xs {
			if !c12RatWithin(x, ch12AnswerMax) {
				ok = false
			}
		}
		if !ok {
			continue
		}
		m := NewMatrixInt(3, 3)
		for j, node := range []int64{p, q, r} {
			m.A[0][j], m.A[1][j], m.A[2][j] = 1, node, node*node
		}
		b := NewVectorInt(3)
		b.V[0], b.V[1], b.V[2] = 1, t, t*t
		inst.Vars["b"] = b
		c12SetInts(inst, map[string]int64{"c12_p": p, "c12_q": q, "c12_r": r, "c12_t": t,
			"c12_D": D, "c12_D1": D1, "c12_D2": D2, "c12_D3": D3})
		inst.Vars["c12_x1"], inst.Vars["c12_x2"], inst.Vars["c12_x3"] = c12Num(xs[0]), c12Num(xs[1]), c12Num(xs[2])
		return m, nil
	}
	return nil, errors.New("ch12_vandermonde3: failed")
}

// ch12_lambda_two_cells：A(λ)=[[a,b,0],[0,λ,e],[-a,λ+c,f]]，λ 出现在第 2 列两处。
// r3+r1 消去第 1 列后按第 1 列展开：det=a((f-e)λ-e(b+c))，λ=e(b+c)/(f-e) 取整数。
// 返回代入 λ 后的数值矩阵；λ 写入 inst.Vars["lambda"]，c 写入 c12_c。
// 配置：a_max（默认 6），entry_max（b,c,e,f 范围，默认 5），lambda_max（默认 10）。
func genCh12LambdaTwoCells(rng *rand.Rand, v Variable, inst *Instance) (interface{}, error) {
	if v.Rows != 3 || v.Cols != 3 {
		return nil, errors.New("ch12_lambda_two_cells: need 3×3")
	}
	aMax := int64(defaultInt(v.Generator, "a_max", 6))
	eMax := int64(defaultInt(v.Generator, "entry_max", 5))
	lMax := int64(defaultInt(v.Generator, "lambda_max", 10))
	for attempt := 0; attempt < 2000; attempt++ {
		a := randNonzeroIn(rng, -aMax, aMax)
		b, c := randNonzeroIn(rng, -eMax, eMax), randNonzeroIn(rng, -eMax, eMax)
		e, f := randNonzeroIn(rng, -eMax, eMax), randIn(rng, -eMax, eMax)
		if f == e {
			continue
		}
		num := e * (b + c)
		if num%(f-e) != 0 {
			continue
		}
		lambda := num / (f - e)
		if abs64(lambda) > lMax {
			continue
		}
		m := NewMatrixInt(3, 3)
		m.A[0] = []int64{a, b, 0}
		m.A[1] = []int64{0, lambda, e}
		m.A[2] = []int64{-a, lambda + c, f}
		inst.Vars["lambda"] = lambda
		c12SetInts(inst, map[string]int64{"c12_a": a, "c12_b": b, "c12_c": c, "c12_e": e, "c12_f": f,
			"c12_bc": b + c, "c12_fe": f - e, "c12_ebc": num, "c12_cb": b + c})
		return m, nil
	}
	return nil, errors.New("ch12_lambda_two_cells: failed")
}

// ch12_rank1_trace：2×2 秩 1 矩阵 A=uv^T（u,v 分量为 [min,max] 内非零整数），tr(A)=v·u≠0，
// 且 A^5=tr^4A 的元素 |·|≤1000。tr 写入 c12_tr，tr^4 写入 c12_tr4。配置 min、max（默认 [-3,3]）。
func genCh12Rank1Trace(rng *rand.Rand, v Variable, inst *Instance) (interface{}, error) {
	if v.Rows != 2 || v.Cols != 2 {
		return nil, errors.New("ch12_rank1_trace: need 2×2")
	}
	min := int64(defaultInt(v.Generator, "min", -3))
	max := int64(defaultInt(v.Generator, "max", 3))
	for attempt := 0; attempt < 2000; attempt++ {
		u := [2]int64{randIn(rng, min, max), randIn(rng, min, max)}
		w := [2]int64{randIn(rng, min, max), randIn(rng, min, max)}
		// 与原题一致：四个元素都非零
		if u[0] == 0 || u[1] == 0 || w[0] == 0 || w[1] == 0 {
			continue
		}
		tr := u[0]*w[0] + u[1]*w[1]
		if tr == 0 {
			continue
		}
		tr4 := tr * tr * tr * tr
		m := NewMatrixInt(2, 2)
		ok := true
		for i := 0; i < 2; i++ {
			for j := 0; j < 2; j++ {
				m.A[i][j] = u[i] * w[j]
				if abs64(m.A[i][j]*tr4) > ch12AnswerMax {
					ok = false
				}
			}
		}
		if !ok {
			continue
		}
		c12SetInts(inst, map[string]int64{"c12_tr": tr, "c12_tr4": tr4})
		return m, nil
	}
	return nil, errors.New("ch12_rank1_trace: failed")
}

// ch12_blockdiag_1_3：4×4 分块对角 diag(a, M)，a∈{±2,…,±a_max}，M=LU（单位下/上三角，元素 [-m_max,m_max]），det M=1，
// 故 A^{-1}=diag(1/a, M^{-1})，M^{-1} 为整数矩阵。配置 a_max（默认 5），m_max（默认 2），inv_max（M^{-1} 元素上限，默认 30）。
func genCh12BlockDiag13(rng *rand.Rand, v Variable, inst *Instance) (interface{}, error) {
	if v.Rows != 4 || v.Cols != 4 {
		return nil, errors.New("ch12_blockdiag_1_3: need 4×4")
	}
	aMax := int64(defaultInt(v.Generator, "a_max", 5))
	mMax := int64(defaultInt(v.Generator, "m_max", 2))
	invMax := int64(defaultInt(v.Generator, "inv_max", 30))
	for attempt := 0; attempt < 500; attempt++ {
		a := randNonzeroIn(rng, -aMax, aMax)
		if abs64(a) < 2 {
			continue
		}
		L, U := NewMatrixInt(3, 3), NewMatrixInt(3, 3)
		for i := 0; i < 3; i++ {
			L.A[i][i], U.A[i][i] = 1, 1
			for j := 0; j < i; j++ {
				L.A[i][j] = randIn(rng, -mMax, mMax)
				U.A[j][i] = randIn(rng, -mMax, mMax)
			}
		}
		M := c12MatMul(L, U)
		Minv, err := MatrixInverseInt(M)
		if err != nil {
			continue
		}
		ok, offDiag := true, 0
		for i := 0; i < 3; i++ {
			for j := 0; j < 3; j++ {
				if abs64(Minv.A[i][j]) > invMax {
					ok = false
				}
				if i != j && M.A[i][j] != 0 {
					offDiag++
				}
			}
		}
		// 至少 4 个非零非对角元，避免 M 退化成近似单位阵
		if !ok || offDiag < 4 {
			continue
		}
		m := NewMatrixInt(4, 4)
		m.A[0][0] = a
		for i := 0; i < 3; i++ {
			for j := 0; j < 3; j++ {
				m.A[i+1][j+1] = M.A[i][j]
			}
		}
		inst.Vars["c12_a"] = a
		inst.Vars["c12_M"] = M
		inst.Vars["c12_Minv"] = Minv
		return m, nil
	}
	return nil, errors.New("ch12_blockdiag_1_3: failed")
}

func c12MatMul(A, B *MatrixInt) *MatrixInt {
	m := NewMatrixInt(A.R, B.C)
	for i := 0; i < A.R; i++ {
		for j := 0; j < B.C; j++ {
			var s int64
			for k := 0; k < A.C; k++ {
				s += A.A[i][k] * B.A[k][j]
			}
			m.A[i][j] = s
		}
	}
	return m
}

// ch12_ab_kab：3×3 A=[[a,0,0],[x,M],[y,M]]（第 1 行只有 a），矩阵方程 AB=kA-B 即 (A+E)B=kA，
// |B|=k^3|A|/|A+E|=k^3·a·det M/((a+1)det(M+E))，可为分数，分子分母 |·|≤1000。
// 配置：k（默认 3），a_max（默认 3），entry_max（x,y 与 M 元素范围，默认 4）。
func genCh12ABkAB(rng *rand.Rand, v Variable, inst *Instance) (interface{}, error) {
	if v.Rows != 3 || v.Cols != 3 {
		return nil, errors.New("ch12_ab_kab: need 3×3")
	}
	k := int64(defaultInt(v.Generator, "k", 3))
	aMax := int64(defaultInt(v.Generator, "a_max", 3))
	eMax := int64(defaultInt(v.Generator, "entry_max", 4))
	for attempt := 0; attempt < 2000; attempt++ {
		a := randNonzeroIn(rng, -aMax, aMax)
		if a == -1 {
			continue
		}
		var mm [4]int64
		for i := range mm {
			mm[i] = randIn(rng, -eMax, eMax)
		}
		detM := mm[0]*mm[3] - mm[1]*mm[2]
		detMpE := (mm[0]+1)*(mm[3]+1) - mm[1]*mm[2]
		if detM == 0 || detMpE == 0 {
			continue
		}
		detA, detApE := a*detM, (a+1)*detMpE
		detB := big.NewRat(k*k*k*detA, detApE)
		if !c12RatWithin(detB, ch12AnswerMax) {
			continue
		}
		m := NewMatrixInt(3, 3)
		m.A[0] = []int64{a, 0, 0}
		m.A[1] = []int64{randIn(rng, -eMax, eMax), mm[0], mm[1]}
		m.A[2] = []int64{randIn(rng, -eMax, eMax), mm[2], mm[3]}
		c12SetInts(inst, map[string]int64{"c12_k": k, "c12_k3": k * k * k, "c12_a": a, "c12_a1": a + 1,
			"c12_detM": detM, "c12_detMpE": detMpE, "c12_detA": detA, "c12_detApE": detApE})
		inst.Vars["c12_detB"] = c12Num(detB)
		return m, nil
	}
	return nil, errors.New("ch12_ab_kab: failed")
}

// c12_tex(x)：把标量变量格式化为 LaTeX（分数用 \frac）。
func exprCh12Tex(inst *Instance, args []string) (interface{}, error) {
	if len(args) != 1 {
		return nil, errors.New("c12_tex expects 1 arg")
	}
	v, err := EvaluateExpression(strings.TrimSpace(args[0]), inst)
	if err != nil {
		return nil, err
	}
	r, err := toRat(v)
	if err != nil {
		return nil, err
	}
	return c12RatTex(r), nil
}

func c12RatTex(r *big.Rat) string {
	if r.IsInt() {
		return r.Num().String()
	}
	sign := ""
	num := new(big.Int).Set(r.Num())
	if num.Sign() < 0 {
		sign = "-"
		num.Neg(num)
	}
	return fmt.Sprintf(`%s\frac{%s}{%s}`, sign, num.String(), r.Denom().String())
}

func c12RatInverse(inst *Instance, name string) ([][]*big.Rat, error) {
	vv, ok := inst.Vars[strings.TrimSpace(name)]
	if !ok {
		return nil, fmt.Errorf("unknown var %s", name)
	}
	A, ok := vv.(*MatrixInt)
	if !ok || A.R != A.C {
		return nil, errors.New("c12_invq: need square matrix")
	}
	n := A.R
	inv := make([][]*big.Rat, n)
	for i := range inv {
		inv[i] = make([]*big.Rat, n)
	}
	for j := 0; j < n; j++ {
		ej := NewVectorInt(n)
		ej.V[j] = 1
		col, err := solveLinearSystemRat(A, ej)
		if err != nil {
			return nil, err
		}
		for i := 0; i < n; i++ {
			inv[i][j] = col[i]
		}
	}
	return inv, nil
}

// c12_invq(A,i,j)：A^{-1} 的 (i,j) 元（有理数）。
func exprCh12InvQ(inst *Instance, args []string) (interface{}, error) {
	if len(args) != 3 {
		return nil, errors.New("c12_invq expects 3 args")
	}
	inv, err := c12RatInverse(inst, args[0])
	if err != nil {
		return nil, err
	}
	i, j := mustAtoi(strings.TrimSpace(args[1])), mustAtoi(strings.TrimSpace(args[2]))
	if i < 1 || j < 1 || i > len(inv) || j > len(inv) {
		return nil, errors.New("c12_invq: index out of range")
	}
	return c12Num(inv[i-1][j-1]), nil
}

// c12Num 整数返回 int64，否则返回 *big.Rat（答案展示时避免出现 "0/1"）。
func c12Num(r *big.Rat) interface{} {
	if r.IsInt() && r.Num().IsInt64() {
		return r.Num().Int64()
	}
	return r
}

// c12_invq_tex(A)：A^{-1} 的 bmatrix LaTeX（分数用 \frac）。
func exprCh12InvQTex(inst *Instance, args []string) (interface{}, error) {
	if len(args) != 1 {
		return nil, errors.New("c12_invq_tex expects 1 arg")
	}
	inv, err := c12RatInverse(inst, args[0])
	if err != nil {
		return nil, err
	}
	rows := make([]string, len(inv))
	for i, row := range inv {
		cells := make([]string, len(row))
		for j, x := range row {
			cells[j] = c12RatTex(x)
		}
		rows[i] = strings.Join(cells, "&")
	}
	return `\begin{bmatrix}` + strings.Join(rows, `\\`) + `\end{bmatrix}`, nil
}

// c12_lambda2_cases(A)：渲染 ch12_lambda_two_cells 生成的方程组，(2,2) 显示 λ，(3,2) 显示 λ+c。
func exprCh12Lambda2Cases(inst *Instance, args []string) (interface{}, error) {
	if len(args) != 1 {
		return nil, errors.New("c12_lambda2_cases expects 1 arg")
	}
	A, ok := inst.Vars[strings.TrimSpace(args[0])].(*MatrixInt)
	if !ok || A.R != 3 || A.C != 3 {
		return nil, errors.New("c12_lambda2_cases: need 3×3 matrix")
	}
	c, _ := inst.Vars["c12_c"].(int64)
	term := func(coef int64, xv string, first bool) string {
		switch {
		case coef == 0:
			return ""
		case coef == 1:
			if first {
				return xv
			}
			return "+" + xv
		case coef == -1:
			return "-" + xv
		case coef > 0 && !first:
			return fmt.Sprintf("+%d%s", coef, xv)
		default:
			return fmt.Sprintf("%d%s", coef, xv)
		}
	}
	lam := func(off int64, first bool) string {
		s := `\lambda x_{2}`
		if off > 0 {
			s = fmt.Sprintf(`(\lambda+%d)x_{2}`, off)
		} else if off < 0 {
			s = fmt.Sprintf(`(\lambda%d)x_{2}`, off)
		}
		if first {
			return s
		}
		return "+" + s
	}
	rows := make([]string, 3)
	for i := 0; i < 3; i++ {
		var sb strings.Builder
		for j := 0; j < 3; j++ {
			first := sb.Len() == 0
			if j == 1 && i >= 1 {
				off := int64(0)
				if i == 2 {
					off = c
				}
				sb.WriteString(lam(off, first))
				continue
			}
			sb.WriteString(term(A.A[i][j], fmt.Sprintf("x_{%d}", j+1), first))
		}
		rows[i] = sb.String() + "=0"
	}
	return `\begin{cases}` + strings.Join(rows, `\\`) + `\end{cases}`, nil
}

// c12_det2(A,i,k,j,l)：A 的第 i、k 行与第 j、l 列交叉处 2×2 子式 a_ij·a_kl - a_il·a_kj。
func exprCh12Det2(inst *Instance, args []string) (interface{}, error) {
	if len(args) != 5 {
		return nil, errors.New("c12_det2 expects 5 args")
	}
	A, ok := inst.Vars[strings.TrimSpace(args[0])].(*MatrixInt)
	if !ok {
		return nil, errors.New("c12_det2: need matrix")
	}
	idx := make([]int, 4)
	for t := range idx {
		idx[t] = mustAtoi(strings.TrimSpace(args[t+1])) - 1
		if idx[t] < 0 || idx[t] >= A.R || idx[t] >= A.C {
			return nil, errors.New("c12_det2: index out of range")
		}
	}
	i, k, j, l := idx[0], idx[1], idx[2], idx[3]
	return A.A[i][j]*A.A[k][l] - A.A[i][l]*A.A[k][j], nil
}
