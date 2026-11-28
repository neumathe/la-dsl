package bank

import (
	"fmt"
	"math/big"
	"sort"
	"testing"

	"github.com/neumathe/la-dsl/dsl"
)

// 本文件验证「基础解系 / 一组基不唯一」时，任一合法答案都判对、非法答案判错。

func altRat(v interface{}) *big.Rat {
	switch x := v.(type) {
	case *big.Rat:
		return new(big.Rat).Set(x)
	case *big.Int:
		return new(big.Rat).SetInt(x)
	case int64:
		return big.NewRat(x, 1)
	case int:
		return big.NewRat(int64(x), 1)
	}
	panic(fmt.Sprintf("unexpected %T", v))
}

func altRank(vecs [][]*big.Rat) int {
	if len(vecs) == 0 {
		return 0
	}
	rows := make([][]*big.Rat, len(vecs))
	for i, v := range vecs {
		rows[i] = make([]*big.Rat, len(v))
		for j := range v {
			rows[i][j] = new(big.Rat).Set(v[j])
		}
	}
	rank := 0
	for col := 0; col < len(rows[0]) && rank < len(rows); col++ {
		piv := -1
		for i := rank; i < len(rows); i++ {
			if rows[i][col].Sign() != 0 {
				piv = i
				break
			}
		}
		if piv < 0 {
			continue
		}
		rows[rank], rows[piv] = rows[piv], rows[rank]
		for i := rank + 1; i < len(rows); i++ {
			f := new(big.Rat).Quo(rows[i][col], rows[rank][col])
			for j := col; j < len(rows[i]); j++ {
				rows[i][j].Sub(rows[i][j], new(big.Rat).Mul(f, rows[rank][j]))
			}
		}
		rank++
	}
	return rank
}

func altCols(m *dsl.MatrixInt, idx []int) [][]*big.Rat {
	out := make([][]*big.Rat, len(idx))
	for k, c := range idx {
		out[k] = make([]*big.Rat, m.R)
		for r := 0; r < m.R; r++ {
			out[k][r] = big.NewRat(m.A[r][c-1], 1)
		}
	}
	return out
}

func altNonZero(v []*big.Rat) bool {
	for _, x := range v {
		if x.Sign() != 0 {
			return true
		}
	}
	return false
}

// TestSpanVectorsAcceptAnyFundamentalSystem 基础解系题：等价基判对，相关/越界/缺失判错，多余向量可留空。
func TestSpanVectorsAcceptAnyFundamentalSystem(t *testing.T) {
	cases := []struct {
		key        string
		start, dim int // 基础解系字段起点、每个向量维数
		nvec       int
	}{
		{"Chapter4_3_1", 0, 5, 4}, {"Chapter4_3_2", 0, 5, 4}, {"Chapter4_3_3", 0, 5, 4},
		{"Chapter4_5_1", 4, 4, 2}, {"Chapter4_5_2", 4, 4, 2}, {"Chapter4_8", 4, 4, 2},
	}
	for _, cs := range cases {
		multi := 0
		for i := 0; i < 40; i++ {
			seed := fmt.Sprintf("span%d", i)
			_, g := ch56Inst(t, cs.key, seed)
			ref := ch56RefAnswers(g)
			vecs := make([][]*big.Rat, cs.nvec)
			for v := 0; v < cs.nvec; v++ {
				vecs[v] = make([]*big.Rat, cs.dim)
				for c := 0; c < cs.dim; c++ {
					vecs[v][c] = altRat(g.AnswerFields[cs.start+v*cs.dim+c].Value)
				}
			}
			k := 0
			for _, v := range vecs {
				if altNonZero(v) {
					k++
				}
			}
			fill := func(vs [][]*big.Rat, emptyZero bool) map[string]string {
				ans := map[string]string{}
				for id, val := range ref {
					ans[id] = val
				}
				for v := 0; v < cs.nvec; v++ {
					for c := 0; c < cs.dim; c++ {
						id := g.AnswerFields[cs.start+v*cs.dim+c].ID
						if emptyZero && !altNonZero(vs[v]) {
							ans[id] = ""
						} else {
							ans[id] = vs[v][c].RatString()
						}
					}
				}
				return ans
			}
			judge := func(vs [][]*big.Rat, emptyZero bool) bool {
				return ch56Judge(t, cs.key, seed, fill(vs, emptyZero)).AllCorrect
			}
			if !judge(vecs, false) || !judge(vecs, true) {
				t.Fatalf("%s %s: reference fundamental system judged wrong", cs.key, seed)
			}
			if k == 0 {
				continue
			}
			// 改动 ξ1 的第一个分量：不再是解。
			bad := cloneVecs(vecs)
			bad[0][0] = new(big.Rat).Add(bad[0][0], big.NewRat(1, 1))
			if judge(bad, false) {
				t.Fatalf("%s %s: vector outside solution space judged correct", cs.key, seed)
			}
			// 少填一个向量。
			short := cloneVecs(vecs)
			for c := range short[k-1] {
				short[k-1][c] = new(big.Rat)
			}
			if judge(short, false) {
				t.Fatalf("%s %s: missing vector judged correct", cs.key, seed)
			}
			if k < 2 {
				continue
			}
			multi++
			// 等价基：(ξ1+ξ2, ξ1-2ξ2, ...)，并整体倒序放置、零向量放在前面。
			alt := cloneVecs(vecs)
			for c := 0; c < cs.dim; c++ {
				a, b := vecs[0][c], vecs[1][c]
				alt[0][c] = new(big.Rat).Add(a, b)
				alt[1][c] = new(big.Rat).Sub(a, new(big.Rat).Mul(big.NewRat(2, 1), b))
			}
			for l, r := 0, len(alt)-1; l < r; l, r = l+1, r-1 {
				alt[l], alt[r] = alt[r], alt[l]
			}
			if !judge(alt, false) || !judge(alt, true) {
				t.Fatalf("%s %s: equivalent fundamental system judged wrong", cs.key, seed)
			}
			// 两个向量线性相关。
			dep := cloneVecs(vecs)
			for c := 0; c < cs.dim; c++ {
				dep[1][c] = new(big.Rat).Mul(big.NewRat(3, 1), vecs[0][c])
			}
			if judge(dep, false) {
				t.Fatalf("%s %s: dependent vectors judged correct", cs.key, seed)
			}
		}
		if cs.key != "Chapter4_5_2" && multi == 0 {
			t.Fatalf("%s: no seed with ≥2 fundamental vectors exercised", cs.key)
		}
	}
}

func cloneVecs(vs [][]*big.Rat) [][]*big.Rat {
	out := make([][]*big.Rat, len(vs))
	for i, v := range vs {
		out[i] = make([]*big.Rat, len(v))
		for j := range v {
			out[i][j] = new(big.Rat).Set(v[j])
		}
	}
	return out
}

// subsetsOf4 返回 {1..4} 中大小为 r 的全部子集（升序）。
func subsetsOf4(r int) [][]int {
	var out [][]int
	for mask := 0; mask < 16; mask++ {
		var s []int
		for i := 0; i < 4; i++ {
			if mask&(1<<i) != 0 {
				s = append(s, i+1)
			}
		}
		if len(s) == r {
			out = append(out, s)
		}
	}
	return out
}

// TestBasisIndexAcceptAnyMaximalIndependentSet 「一组基 / 极大无关组」下标题：任一合法组判对，相关组判错。
func TestBasisIndexAcceptAnyMaximalIndependentSet(t *testing.T) {
	cases := []struct {
		key, mvar string
		start     int
	}{
		{"Chapter7_5_1", "A", 1}, {"Chapter7_5_2", "A", 1}, {"Chapter7_5_3", "A", 1},
		{"Chapter4_1", "M", 1}, {"Chapter3_7", "A", 0},
	}
	for _, cs := range cases {
		alts := 0
		for i := 0; i < 40; i++ {
			seed := fmt.Sprintf("bidx%d", i)
			inst, g := ch56Inst(t, cs.key, seed)
			M := ch56Mat(t, inst, cs.mvar)
			r := altRank(altCols(M, []int{1, 2, 3, 4}))
			refSet := []int{}
			for f := 0; f < 4; f++ {
				if v := altRat(g.AnswerFields[cs.start+f].Value); v.Sign() != 0 {
					refSet = append(refSet, int(v.Num().Int64()))
				}
			}
			sort.Ints(refSet)
			for _, sub := range subsetsOf4(r) {
				ans := ch56RefAnswers(g)
				for f := 0; f < 4; f++ {
					ans[g.AnswerFields[cs.start+f].ID] = "0"
					if f < len(sub) {
						ans[g.AnswerFields[cs.start+f].ID] = fmt.Sprint(sub[f])
					}
				}
				valid := altRank(altCols(M, sub)) == r
				got := ch56Judge(t, cs.key, seed, ans).AllCorrect
				if got != valid {
					t.Fatalf("%s %s: subset %v valid=%v judged=%v", cs.key, seed, sub, valid, got)
				}
				if valid && fmt.Sprint(sub) != fmt.Sprint(refSet) {
					alts++
				}
			}
		}
		if cs.key != "Chapter7_5_3" && alts == 0 {
			t.Fatalf("%s: no alternative basis exercised", cs.key)
		}
	}
}

// TestChapter3_11AlternativeBasisRepresentation 3_11：换一组极大无关组并给出相应表示式也判对。
func TestChapter3_11AlternativeBasisRepresentation(t *testing.T) {
	key := "Chapter3_11"
	alts := 0
	for i := 0; i < 40; i++ {
		seed := fmt.Sprintf("rep%d", i)
		_, g := ch56Inst(t, key, seed)
		ids := BlankIDs(key, 24)
		ref := ch56RefAnswers(g)
		if !ch56Judge(t, key, seed, ref).AllCorrect {
			t.Fatalf("%s: reference judged wrong", seed)
		}
		// α4 = c1α1 + c2α2 + c3α3
		c := []*big.Rat{altRat(g.AnswerFields[7].Value), altRat(g.AnswerFields[9].Value), altRat(g.AnswerFields[11].Value)}
		for drop := 0; drop < 3; drop++ {
			if c[drop].Sign() == 0 {
				continue
			}
			// 以 {1..4}\{drop+1} 为无关组：α_{drop+1} = (α4 - Σ_{j≠drop} c_j α_j) / c_drop
			basis := []int{}
			for j := 1; j <= 4; j++ {
				if j != drop+1 {
					basis = append(basis, j)
				}
			}
			ans := map[string]string{}
			for id, v := range ref {
				ans[id] = v
			}
			for f := 0; f < 4; f++ {
				ans[ids[2+f]] = "0"
				if f < len(basis) {
					ans[ids[2+f]] = fmt.Sprint(basis[f])
				}
			}
			for f := 6; f < 24; f++ {
				ans[ids[f]] = ""
			}
			ans[ids[6]] = fmt.Sprint(drop + 1)
			term := 0
			for _, j := range basis {
				coef := new(big.Rat)
				if j == 4 {
					coef.Quo(big.NewRat(1, 1), c[drop])
				} else {
					coef.Quo(new(big.Rat).Neg(c[j-1]), c[drop])
				}
				ans[ids[7+2*term]] = coef.RatString()
				ans[ids[8+2*term]] = fmt.Sprint(j)
				term++
			}
			res := ch56Judge(t, key, seed, ans)
			if !res.AllCorrect {
				t.Fatalf("%s drop α%d: alternative basis+representation judged wrong: %+v", seed, drop+1, res.Fields)
			}
			alts++
			// 系数写错：无关组仍判对，表示式判错。
			ans[ids[7]] = new(big.Rat).Add(altRatFromString(t, ans[ids[7]]), big.NewRat(1, 1)).RatString()
			res = ch56Judge(t, key, seed, ans)
			if res.AllCorrect {
				t.Fatalf("%s: wrong representation judged correct", seed)
			}
			for _, fj := range res.Fields {
				if fj.ID == ids[2] && !fj.Correct {
					t.Fatalf("%s: basis field should stay correct when only representation is wrong", seed)
				}
			}
		}
		// 不能用相关组：{1,2,3,4} 全填。
		bad := map[string]string{}
		for id, v := range ref {
			bad[id] = v
		}
		for f := 0; f < 4; f++ {
			bad[ids[2+f]] = fmt.Sprint(f + 1)
		}
		if ch56Judge(t, key, seed, bad).AllCorrect {
			t.Fatalf("%s: dependent set judged correct", seed)
		}
	}
	if alts == 0 {
		t.Fatal("no alternative basis exercised")
	}
}

func altRatFromString(t *testing.T, s string) *big.Rat {
	t.Helper()
	r, ok := new(big.Rat).SetString(s)
	if !ok {
		t.Fatalf("bad rat %q", s)
	}
	return r
}

// TestChapter3_11LenientLayouts 3_11：无关组不补 0 直接接被表示下标、或系数与下标分组写，只要等式成立也判对。
func TestChapter3_11LenientLayouts(t *testing.T) {
	key := "Chapter3_11"
	ids := BlankIDs(key, 24)
	for i := 0; i < 40; i++ {
		seed := fmt.Sprintf("lenient%d", i)
		_, g := ch56Inst(t, key, seed)
		ref := ch56RefAnswers(g)
		basis := []string{ref[ids[2]], ref[ids[3]], ref[ids[4]]}
		coefs := []string{ref[ids[7]], ref[ids[9]], ref[ids[11]]}
		cols := []string{ref[ids[8]], ref[ids[10]], ref[ids[12]]}
		build := func(seq []string) map[string]string {
			ans := map[string]string{ids[0]: ref[ids[0]], ids[1]: ref[ids[1]]}
			for f := 2; f < 24; f++ {
				ans[ids[f]] = "0"
				if f-2 < len(seq) {
					ans[ids[f]] = seq[f-2]
				}
			}
			return ans
		}
		// 图 1：1,2,3,4,c1,1,c2,2,c3,3
		seq := append(append([]string{}, basis...), ref[ids[6]])
		for k := range coefs {
			seq = append(seq, coefs[k], cols[k])
		}
		if res := ch56Judge(t, key, seed, build(seq)); !res.AllCorrect {
			t.Fatalf("%s: unpadded basis layout judged wrong: %+v", seed, res.Fields)
		}
		// 图 3：1,2,3,0,4,c1,c2,c3,1,2,3
		seq = append(append(append([]string{}, basis...), "0", ref[ids[6]]), coefs...)
		seq = append(seq, cols...)
		if res := ch56Judge(t, key, seed, build(seq)); !res.AllCorrect {
			t.Fatalf("%s: grouped coef/index layout judged wrong: %+v", seed, res.Fields)
		}
		// 分组写但系数错：仍判错。
		seq[5] = new(big.Rat).Add(altRatFromString(t, seq[5]), big.NewRat(1, 1)).RatString()
		if ch56Judge(t, key, seed, build(seq)).AllCorrect {
			t.Fatalf("%s: wrong grouped coefficient judged correct", seed)
		}
	}
}
