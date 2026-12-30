package lua

import (
	"fmt"
	"maps"
	"math/rand"
	"slices"
	"sync"
	"testing"
)

// A table must behave as one that keeps its keys in maps, with any number of
// them, whether its fields are shared or not.
func TestTableFieldsAgreeWithAMap(t *testing.T) {
	for seed := range int64(300) {
		r := rand.New(rand.NewSource(seed))
		tb, want, order := newLTable(0, r.Intn(4)), map[LValue]LValue{}, []LValue{}
		var others []*LTable // copies, which no later change may reach
		var then []map[LValue]LValue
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
			if tb.dict == nil && r.Intn(20) == 0 {
				tb.Share()
				others, then = append(others, tb), append(then, maps.Clone(want))
				tb = tb.Copy()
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
		for i, o := range others {
			check(o, then[i])
		}
	}
}

// Two programs change what they got of the same record at the same time.
func TestSharedFieldsAmongGoroutines(t *testing.T) {
	record := newLTable(0, 3)
	for i := range 20 {
		record.RawSetString(fmt.Sprint("f", i), LNumber(i))
	}
	record.Share()
	var all sync.WaitGroup
	for g := range 8 {
		all.Add(1)
		go func() {
			defer all.Done()
			for range 200 {
				mine := record.Copy()
				if mine.RawGetString("f3") != LNumber(3) {
					t.Error("a change of another came in")
				}
				mine.RawSetString("f3", LNumber(100+g))
				mine.RawSetString("new", LTrue)
				if mine.RawGetString("f3") != LNumber(100+g) || mine.RawGetString("f19") != LNumber(19) {
					t.Error("a change was lost")
				}
			}
		}()
	}
	all.Wait()
	if record.RawGetString("f3") != LNumber(3) || record.RawGetString("new") != LNil {
		t.Fatal("the record changed")
	}
}

func BenchmarkRowsOfARecord(b *testing.B) {
	record := newLTable(0, 6)
	for i := range 6 {
		record.RawSetString(fmt.Sprint("field", i), LNumber(i))
	}
	record.Share()
	b.ReportAllocs()
	for range b.N {
		_ = record.Copy().RawGetString("field5")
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
