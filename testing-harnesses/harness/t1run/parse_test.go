package main

import "testing"

// A failing test that quotes a child test process (the helper-process pattern of the crash tests) prints the
// child's result lines indented inside its own failure. DF39 found the authority lane failing whole batches for
// it ("tests outside the selection ran: TestAuthHelperProcess"): 46 bystanders were reported failed. Only a
// top-level line, or an indented subtest line, is a result of this process.
func TestQuotedChildResultIsNotAResult(t *testing.T) {
	out := `=== RUN   TestParent
=== RUN   TestParent/cut
    x_test.go:10: helper at cut#1 failed unexpectedly: exit status 1
        --- FAIL: TestHelper (0.06s)
            x_test.go:20: stale generation
        FAIL
        
--- FAIL: TestParent (0.38s)
    --- FAIL: TestParent/cut (0.09s)
=== RUN   TestBystander
--- PASS: TestBystander (0.01s)
FAIL
`
	final, retry := judge([]string{"TestParent", "TestBystander"}, out, outcome{Exit: 1})
	if len(retry) != 0 || len(final) != 2 {
		t.Fatalf("final %v retry %v", final, retry)
	}
	if final["TestParent"].Status != stFail || final["TestBystander"].Status != "pass" {
		t.Fatalf("parent %s bystander %s", final["TestParent"].Status, final["TestBystander"].Status)
	}
	// An unindented foreign result line is still a whole-process inconsistency.
	final, _ = judge([]string{"TestBystander"}, "=== RUN   TestBystander\n--- PASS: TestBystander (0.01s)\n--- PASS: TestOther (0.01s)\nPASS\n", outcome{})
	if final["TestBystander"].Status != stFail {
		t.Fatalf("foreign top-level result accepted: %s", final["TestBystander"].Status)
	}
}
