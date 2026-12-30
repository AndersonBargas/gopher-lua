package lua

import (
	"fmt"
	"math/rand"
	"slices"
	"testing"
)

// A table must behave as one that keeps its keys in maps, with any number of
// them.
func TestTableFieldsAgreeWithAMap(t *testing.T) {
	for seed := range int64(300) {
		r := rand.New(rand.NewSource(seed))
		tb, want, order := newLTable(0, r.Intn(4)), map[LValue]LValue{}, []LValue{}
		for step := range 200 {
			var key LValue = LString(fmt.Sprint("k", r.Intn(1+int(seed)%40)))
			if seed%3 == 0 && r.Intn(4) == 0 {
				key = LBool(r.Intn(2) == 0)
			}
			var value LValue = LNumber(step)
			if r.Intn(4) == 0 {
				value = LNil
				delete(want, key)
			} else {
				want[key] = value
				if !slices.Contains(order, key) {
					order = append(order, key)
				}
			}
			if s, ok := key.(LString); ok && r.Intn(2) == 0 {
				tb.RawSetString(string(s), value)
			} else {
				tb.RawSet(key, value)
			}
		}
		check := func(tb *LTable, want map[LValue]LValue) {
			t.Helper()
			for _, k := range order {
				w, ok := want[k]
				if !ok {
					w = LNil
				}
				if got := tb.RawGet(k); got != w {
					t.Fatalf("seed %d: %v is %v and should be %v", seed, k, got, w)
				}
				if got := tb.RawGetH(k); got != w {
					t.Fatalf("seed %d: %v is %v and should be %v", seed, k, got, w)
				}
			}
			var gone []LValue
			for k, v := tb.Next(LNil); k != LNil; k, v = tb.Next(k) {
				if want[k] != v {
					t.Fatalf("seed %d: next gives %v = %v", seed, k, v)
				}
				gone = append(gone, k)
			}
			left := slices.DeleteFunc(slices.Clone(order), func(k LValue) bool { _, ok := want[k]; return !ok })
			if !slices.Equal(gone, left) {
				t.Fatalf("seed %d: next goes %v and the keys came %v", seed, gone, left)
			}
			n := 0
			tb.ForEach(func(k, v LValue) {
				if n++; want[k] != v {
					t.Fatalf("seed %d: each gives %v = %v", seed, k, v)
				}
			})
			if n != len(want) {
				t.Fatalf("seed %d: each gives %d of %d", seed, n, len(want))
			}
		}
		check(tb, want)
	}
}

func BenchmarkBuildRow(b *testing.B) {
	names := []string{"id", "name", "job_title", "level", "country", "position"}
	b.ReportAllocs()
	for range b.N {
		row := newLTable(0, len(names))
		for _, n := range names {
			row.RawSetString(n, LTrue)
		}
	}
}
