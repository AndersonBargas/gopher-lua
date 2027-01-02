package lua

import "testing"

// Lua evaluates all expressions before it assigns any (5.1 manual, 2.4.3).
func TestMultipleAssignmentEvaluatesFirst(t *testing.T) {
	runAssignments(t, []assignment{
		{"swap", `local a, b = 1, 2; a, b = b, a; return a .. " " .. b`, "2 1"},
		{"rotate", `local a, b, c = 1, 2, 3; a, b, c = b, c, a; return a .. " " .. b .. " " .. c`, "2 3 1"},
		{"constant, then the old value", `local a, b = 1, 2; a, b = 5, a; return a .. " " .. b`, "5 1"},
		{"expressions", `local a, b = 1, 2; a, b = a + b, a - b; return a .. " " .. b`, "3 -1"},
		{"field and local", `local a, b, o = 1, 2, {}; o.x, a = a, b; return o.x .. " " .. a`, "1 2"},
		{"local and field", `local a, o = 1, {x = 2}; a, o.x = o.x, a; return a .. " " .. o.x`, "2 1"},
		{"item and local", `local p, t = {1, 2, 3}, 99; p[2], t = t, p[2]; return p[2] .. " " .. t`, "99 2"},
		{"items", `local p = {1, 2}; p[1], p[2] = p[2], p[1]; return p[1] .. " " .. p[2]`, "2 1"},
		{"the index is the old one", `local i, a = 1, {}; i, a[i] = i + 1, 20; return i .. " " .. a[1]`, "2 20"},
		{"the table is the old one", `local a = {}; local old = a; a.x, a = 1, {x = 2}; return old.x .. " " .. a.x`, "1 2"},
		{"fewer expressions", `local a, b = 1, 2; a, b = b; return a .. " " .. tostring(b)`, "2 nil"},
		{"more expressions", `local a, b = 1, 2; a, b = b, a, a; return a .. " " .. b`, "2 1"},
		{"a call last", `local a, b, c = 1, 2, 3; local function f(...) return ... end; a, b, c = c, f(a, b); return a .. " " .. b .. " " .. c`, "3 1 2"},
		{"varargs last", `local function f(...) local a, b, c = 1, 2, 3; a, b, c = c, ...; return a .. " " .. b .. " " .. c end; return f(8, 9)`, "3 8 9"},
		{"a call sees the old value", `local a, b = 1, 2; local function f() return a end; a, b = 5, f(); return a .. " " .. b`, "5 1"},
		{"a call changes a value already read", `local a, b, o = 1, 2, {}; local function f() a = 7; return 3 end; o.x, b = a, f(); return o.x .. " " .. b`, "1 3"},
		{"and, or", `local a, b = nil, 2; a, b = a or b, a and b; return a .. " " .. tostring(b)`, "2 nil"},
		{"one target and a call", `local a, o = 1, {}; local function f() a = 7 end; o.x = a, f(); return o.x .. " " .. a`, "1 7"},
		{"globals", `x, y = 1, 2; x, y = y, x; return x .. " " .. y`, "2 1"},
		{"upvalues", `local a, b = 1, 2; local function f() a, b = b, a end; f(); return a .. " " .. b`, "2 1"},
	})
}

// An "and" that stops early gives the value it stopped at.
func TestAssignmentOfAndOr(t *testing.T) {
	runAssignments(t, []assignment{
		{"a call that gives false", `local function f() return false end; local y = 42; y = f() and 5; return tostring(y)`, "false"},
		{"a field that is missing", `local t, x = {}, 42; x = t.missing and 9; return tostring(x)`, "nil"},
		{"goes on", `local function f() return true end; local y = 42; y = f() and 5; return tostring(y)`, "5"},
		{"or stops early", `local function f() return 7 end; local y = 42; y = f() or 5; return tostring(y)`, "7"},
		{"of itself", `local y = 42; y = y and y + 1 or 0; return tostring(y)`, "43"},
		{"nested", `local function f() return false end; local y = 42; y = (f() and 5) or (f() and 6); return tostring(y)`, "false"},
	})
}

type assignment struct{ name, source, want string }

func runAssignments(t *testing.T, tests []assignment) {
	t.Helper()
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			L := NewState()
			defer L.Close()
			if err := L.DoString(test.source); err != nil {
				t.Fatal(err)
			}
			if got := L.Get(-1).String(); got != test.want {
				t.Errorf("got %s, want %s", got, test.want)
			}
		})
	}
}
