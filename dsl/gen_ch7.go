package dsl

import (
	"errors"
	"fmt"
	"math/big"
	"math/rand"
	"strings"
)

// 第 7 章（线性空间与线性变换）专用生成器与表达式：复现原始题单的整数构造。

func init() {
	registerMatrixGenerator("ch7_unimodular", genMatrixCh7Unimodular)
	registerMatrixGenerator("ch7_rank_lu", genMatrixCh7RankLU)
	registerMatrixGenerator("ch7_upper_tri", genMatrixCh7UpperTri)
	registerMatrixGenerator("ch7_upper_unit_factored", genMatrixCh7UpperUnitFactored)
	registerExprFunc("ch7_mat22_vec", exprCh7Mat22Vec)
	registerExprFunc("ch7_mat22_col", exprCh7Mat22Col)
	registerExprFunc("ch7_rref", exprCh7Rref)
	registerExprFunc("ch7_trace", exprCh7Trace)
}

// ch7UnimodularN 由若干初等行变换 r_i += k r_j 叠加得到 n×n、det=1 的整数矩阵，
// 元素绝对值不超过 vmax；至少有 minOff 个非对角元非零，避免退化为单位阵。
func ch7UnimodularN(rng *rand.Rand, n int, vmax int64) (*MatrixInt, error) {
	for attempt := 0; attempt < 500; attempt++ {
		m := NewMatrixInt(n, n)
		for i := 0; i < n; i++ {
			m.A[i][i] = 1
		}
		steps := n + 1 + rng.Intn(2*n)
		for s := 0; s < steps; s++ {
			i, j := rng.Intn(n), rng.Intn(n)
			if i == j {
				continue
			}
			k := randNonzeroIn(rng, -2, 2)
			for c := 0; c < n; c++ {
				m.A[i][c] += k * m.A[j][c]
			}
		}
		ok, off := true, 0
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				if abs64(m.A[i][j]) > vmax {
					ok = false
				}
				if i != j && m.A[i][j] != 0 {
					off++
				}
			}
		}
		// 要求下三角和上三角都有非零元，保证不是三角阵（与原题“非三角基”一致）
		lower, upper := false, false
		for i := 0; i < n; i++ {
			for j := 0; j < n; j++ {
				if m.A[i][j] != 0 && i > j {
					lower = true
				}
				if m.A[i][j] != 0 && i < j {
					upper = true
				}
			}
		}
		if ok && off >= n && lower && upper {
			return m, nil
		}
	}
	return nil, errors.New("ch7_unimodular: failed")
}

// genMatrixCh7Unimodular n×n、det=1、非三角的整数矩阵：逆矩阵也是整数矩阵。
// 配置：max（元素绝对值上限，默认 4）。
func genMatrixCh7Unimodular(rng *rand.Rand, v Variable, _ *Instance) (interface{}, error) {
	if v.Rows == 0 || v.Rows != v.Cols {
		return nil, errors.New("ch7_unimodular: need square")
	}
	return ch7UnimodularN(rng, v.Rows, int64(defaultInt(v.Generator, "max", 4)))
}

// genMatrixCh7RankLU m×n、秩 r：A=L·R，R=[E_r | C] 为行最简形（主元列为前 r 列），
// L 的前 r 行为 det=1 整数阵、其余行随机，故行最简形全为整数、前 r 列为极大无关组。
// 配置：rank、l_max（L 元素上限，默认 3）、c_min/c_max（C 元素范围，默认 [-3,3]）、entry_max（A 元素上限，默认 30）。
func genMatrixCh7RankLU(rng *rand.Rand, v Variable, _ *Instance) (interface{}, error) {
	m, n := v.Rows, v.Cols
	r := defaultInt(v.Generator, "rank", 2)
	if r <= 0 || r > m || r > n {
		return nil, errors.New("ch7_rank_lu: bad rank")
	}
	lmax := int64(defaultInt(v.Generator, "l_max", 3))
	cmin := int64(defaultInt(v.Generator, "c_min", -3))
	cmax := int64(defaultInt(v.Generator, "c_max", 3))
	entryMax := int64(defaultInt(v.Generator, "entry_max", 30))
	for attempt := 0; attempt < 500; attempt++ {
		top := NewMatrixInt(1, 1)
		top.A[0][0] = 1
		if r > 1 {
			var err error
			if top, err = ch7UnimodularN(rng, r, lmax); err != nil {
				return nil, err
			}
		}
		L := NewMatrixInt(m, r)
		for i := 0; i < m; i++ {
			for j := 0; j < r; j++ {
				if i < r {
					L.A[i][j] = top.A[i][j]
				} else {
					L.A[i][j] = randIn(rng, -lmax, lmax)
				}
			}
		}
		R := NewMatrixInt(r, n)
		for i := 0; i < r; i++ {
			R.A[i][i] = 1
		}
		// 每个非主元列至少用到 min(r,2) 个主元列（与原题 α3=43α1-8α2 一致），且非主元列两两不平行。
		need := r
		if need > 2 {
			need = 2
		}
		for j := r; j < n; j++ {
			for {
				nz := 0
				for i := 0; i < r; i++ {
					R.A[i][j] = randIn(rng, cmin, cmax)
					if R.A[i][j] != 0 {
						nz++
					}
				}
				if nz >= need {
					break
				}
			}
		}
		parallel := false
		for j1 := r; j1 < n; j1++ {
			for j2 := j1 + 1; j2 < n; j2++ {
				p := true
				for a := 0; a < r; a++ {
					for b := 0; b < r; b++ {
						if R.A[a][j1]*R.A[b][j2] != R.A[b][j1]*R.A[a][j2] {
							p = false
						}
					}
				}
				parallel = parallel || p
			}
		}
		if parallel {
			continue
		}
		A := NewMatrixInt(m, n)
		ok := true
		for i := 0; i < m; i++ {
			for j := 0; j < n; j++ {
				var s int64
				for k := 0; k < r; k++ {
					s += L.A[i][k] * R.A[k][j]
				}
				if abs64(s) > entryMax {
					ok = false
				}
				A.A[i][j] = s
			}
		}
		if ok && matrixRankRat(A) == r {
			return A, nil
		}
	}
	return nil, errors.New("ch7_rank_lu: failed")
}

// genMatrixCh7UpperTri n×n 上三角：对角元取自 diag_set（默认 ±1,±2,±3，可含 ±1），
// 严格上三角取 [off_min,off_max]。
func genMatrixCh7UpperTri(rng *rand.Rand, v Variable, _ *Instance) (interface{}, error) {
	n := v.Rows
	if n == 0 || n != v.Cols {
		return nil, errors.New("ch7_upper_tri: need square")
	}
	diag := interfaceToIntSlice(v.Generator["diag_set"])
	if len(diag) == 0 {
		diag = []int64{-3, -2, -1, 1, 2, 3}
	}
	omin := int64(defaultInt(v.Generator, "off_min", -2))
	omax := int64(defaultInt(v.Generator, "off_max", 2))
	m := NewMatrixInt(n, n)
	for i := 0; i < n; i++ {
		m.A[i][i] = diag[rng.Intn(len(diag))]
		for j := i + 1; j < n; j++ {
			m.A[i][j] = randIn(rng, omin, omax)
		}
	}
	return m, nil
}

// genMatrixCh7UpperUnitFactored 3×3 P=E_{12}(a)·E_{23}(b)=[[1,a,ab],[0,1,b],[0,0,1]]，
// 则 P^{-1}=[[1,-a,0],[0,1,-b],[0,0,1]]（原题 a=-3,b=4）。配置：min、max（a、b 非零范围，默认 [-3,3]）。
func genMatrixCh7UpperUnitFactored(rng *rand.Rand, v Variable, _ *Instance) (interface{}, error) {
	if v.Rows != 3 || v.Cols != 3 {
		return nil, errors.New("ch7_upper_unit_factored: need 3×3")
	}
	min := int64(defaultInt(v.Generator, "min", -3))
	max := int64(defaultInt(v.Generator, "max", 3))
	a, b := randNonzeroIn(rng, min, max), randNonzeroIn(rng, min, max)
	m := NewMatrixInt(3, 3)
	m.A[0] = []int64{1, a, a * b}
	m.A[1] = []int64{0, 1, b}
	m.A[2] = []int64{0, 0, 1}
	return m, nil
}

func ch7Mat22Latex(e [4]int64) string {
	return fmt.Sprintf(`\begin{bmatrix}%d&%d\\%d&%d\end{bmatrix}`, e[0], e[1], e[2], e[3])
}

// exprCh7Mat22Vec ch7_mat22_vec(a)：把 4 维向量按行排成 2×2 矩阵的 LaTeX。
func exprCh7Mat22Vec(inst *Instance, args []string) (interface{}, error) {
	if len(args) != 1 {
		return nil, errors.New("ch7_mat22_vec expects (a)")
	}
	x, ok := inst.Vars[strings.TrimSpace(args[0])].(*VectorInt)
	if !ok || x.N != 4 {
		return nil, errors.New("ch7_mat22_vec: need 4-vector")
	}
	return ch7Mat22Latex([4]int64{x.V[0], x.V[1], x.V[2], x.V[3]}), nil
}

// exprCh7Mat22Col ch7_mat22_col(B,j)：把 4×4 矩阵第 j 列按行排成 2×2 矩阵的 LaTeX。
func exprCh7Mat22Col(inst *Instance, args []string) (interface{}, error) {
	if len(args) != 2 {
		return nil, errors.New("ch7_mat22_col expects (B,j)")
	}
	B, ok := inst.Vars[strings.TrimSpace(args[0])].(*MatrixInt)
	if !ok || B.R != 4 {
		return nil, errors.New("ch7_mat22_col: need 4-row matrix")
	}
	j := mustAtoi(strings.TrimSpace(args[1]))
	if j < 1 || j > B.C {
		return nil, errors.New("ch7_mat22_col: column out of range")
	}
	return ch7Mat22Latex([4]int64{B.A[0][j-1], B.A[1][j-1], B.A[2][j-1], B.A[3][j-1]}), nil
}

// exprCh7Rref ch7_rref(A)：整数矩阵的行最简形（要求结果全为整数，ch7_rank_lu 构造保证这一点）。
func exprCh7Rref(inst *Instance, args []string) (interface{}, error) {
	if len(args) != 1 {
		return nil, errors.New("ch7_rref expects (A)")
	}
	A, ok := inst.Vars[strings.TrimSpace(args[0])].(*MatrixInt)
	if !ok {
		return nil, errors.New("ch7_rref: need matrix")
	}
	rows := ch7RrefRat(A)
	out := NewMatrixInt(A.R, A.C)
	for i := range rows {
		for j, x := range rows[i] {
			if !x.IsInt() {
				return nil, fmt.Errorf("ch7_rref: non-integer entry %s", x.RatString())
			}
			out.A[i][j] = x.Num().Int64()
		}
	}
	return out, nil
}

// exprCh7Trace ch7_trace(A)：方阵的迹。
func exprCh7Trace(inst *Instance, args []string) (interface{}, error) {
	if len(args) != 1 {
		return nil, errors.New("ch7_trace expects (A)")
	}
	A, ok := inst.Vars[strings.TrimSpace(args[0])].(*MatrixInt)
	if !ok || A.R != A.C {
		return nil, errors.New("ch7_trace: need square matrix")
	}
	var t int64
	for i := 0; i < A.R; i++ {
		t += A.A[i][i]
	}
	return t, nil
}

// ch7RrefRat 有理数行最简形（含正确的行交换）。
func ch7RrefRat(M *MatrixInt) [][]*big.Rat {
	mat := make([][]*big.Rat, M.R)
	for i := range mat {
		mat[i] = make([]*big.Rat, M.C)
		for j := range mat[i] {
			mat[i][j] = new(big.Rat).SetInt64(M.A[i][j])
		}
	}
	row := 0
	for col := 0; col < M.C && row < M.R; col++ {
		p := -1
		for i := row; i < M.R; i++ {
			if mat[i][col].Sign() != 0 {
				p = i
				break
			}
		}
		if p < 0 {
			continue
		}
		mat[p], mat[row] = mat[row], mat[p]
		pv := new(big.Rat).Set(mat[row][col])
		for j := range mat[row] {
			mat[row][j] = new(big.Rat).Quo(mat[row][j], pv)
		}
		for i := range mat {
			if i == row || mat[i][col].Sign() == 0 {
				continue
			}
			f := new(big.Rat).Set(mat[i][col])
			for j := range mat[i] {
				mat[i][j] = new(big.Rat).Sub(mat[i][j], new(big.Rat).Mul(f, mat[row][j]))
			}
		}
		row++
	}
	return mat
}
