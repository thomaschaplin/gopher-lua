package lua

import "testing"

// A caught error must close only the upvalues of the frames it unwinds.
// Upstream closes every frame's (yuin/gopher-lua#448), so a closure made
// before the error stops sharing its variable with the function that is
// still running. Fixed here by yuin/gopher-lua#570.
func TestCaughtErrorKeepsUpvaluesShared(t *testing.T) {
	cases := []struct{ name, src, want string }{
		{"a config's optional require, then a flag a keymap reads", `
local use_icons = false
local keymap = function() return use_icons end
pcall(require, "not-installed")
use_icons = true
result = keymap()`, "true"},
		{"pcall in a function the closure is passed to", `
local function run(cb) pcall(function() error("boom") end) end
function outer()
  local opened = false
  local get = function() return opened end
  run(get); opened = true; return get()
end
result = outer()`, "true"},
		{"pcall directly in the function", `
function outer()
  local opened = false
  local get = function() return opened end
  pcall(function() error("boom") end); opened = true; return get()
end
result = outer()`, "true"},
		{"error raised by a Go function", `
function outer()
  local opened = false
  local get = function() return opened end
  pcall(function() tonumber() end); opened = true; return get()
end
result = outer()`, "true"},
		{"written through the closure, read by the function", `
function outer()
  local opened = false
  local set = function() opened = true end
  pcall(error, "x"); set(); return opened
end
result = outer()`, "true"},
		{"the example in #448", `
local a
function Use_a() return a('test') end
pcall(function() error('an error') end)
a = function(p) return p end
result = Use_a()`, "test"},
		{"xpcall", `
function outer()
  local opened = false
  local get = function() return opened end
  xpcall(function() error("boom") end, function(e) return e end)
  opened = true; return get()
end
result = outer()`, "true"},
		{"a failed xpcall's own closure keeps its value", `
local keep
xpcall(function() local x = 41; keep = function() return x + 1 end; error("boom") end, function(e) return e end)
local junk = {1, 2, 3, 4, 5, 6, 7, 8}
result = keep()`, "42"},
		{"pcall nested in xpcall: the handler sees the live value", `
local seen
function outer()
  local v = "before"
  local get = function() return v end
  xpcall(function()
    pcall(function() error("inner") end)
    v = "after"
    error("outer")
  end, function(e) seen = get(); return e end)
  return seen
end
result = outer()`, "after"},
		{"a coroutine catching an error", `
function outer()
  local n = 0
  local get = function() return n end
  local co = coroutine.create(function()
    pcall(function() error("boom") end)
    coroutine.yield()
  end)
  coroutine.resume(co); n = 5; coroutine.resume(co)
  return get()
end
result = outer()`, "5"},
		{"many caught errors in a loop", `
function outer()
  local n = 0
  local get = function() return n end
  for i = 1, 100 do pcall(error, "x"); n = n + 1 end
  return get()
end
result = outer()`, "100"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			L := NewState()
			defer L.Close()
			if err := L.DoString(c.src); err != nil {
				t.Fatal(err)
			}
			if got := L.GetGlobal("result").String(); got != c.want {
				t.Errorf("got %s, want %s", got, c.want)
			}
		})
	}
}
