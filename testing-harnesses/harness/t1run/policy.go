package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"os"
	"regexp"
	"sort"
	"strings"
)

// Qualification policy. A skip is acceptable only when the skip policy names that exact test, for this mode, with a
// reason the test actually printed. A baseline (the per-test outcomes of the predecessor qualification) turns a
// removed test or a PASS that became a SKIP into a failure unless an acknowledgement names it with a reason; so does a
// test that failed earlier for the same identity and passes now (a flaky sequence is investigated, not retried green).

type skipRule struct {
	Modes  []string
	Test   string
	Reason string // substring of the skip message
	Needs  string // what enables the test (documentation)
	Line   int
}

type skipPolicy struct {
	rules map[string][]skipRule
	path  string
}

// loadSkipPolicy reads TSV lines: MODES<TAB>TEST<TAB>REASON-SUBSTRING<TAB>ENABLED-BY. MODES is a comma list of
// normal, race, authority, authority-race or *. Names are exact; regular expressions are refused.
func loadSkipPolicy(path string) (*skipPolicy, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	p := &skipPolicy{rules: map[string][]skipRule{}, path: path}
	sc := bufio.NewScanner(f)
	n := 0
	for sc.Scan() {
		n++
		l := sc.Text()
		if strings.TrimSpace(l) == "" || strings.HasPrefix(l, "#") {
			continue
		}
		c := strings.Split(l, "\t")
		if len(c) < 4 {
			return nil, fmt.Errorf("%s:%d: want 4 tab-separated fields (modes, test, reason, enabled-by)", path, n)
		}
		r := skipRule{Modes: strings.Split(c[0], ","), Test: c[1], Reason: c[2], Needs: c[3], Line: n}
		if !testName.MatchString(r.Test) {
			return nil, fmt.Errorf("%s:%d: %q is not an exact test name", path, n, r.Test)
		}
		if strings.TrimSpace(r.Reason) == "" {
			return nil, fmt.Errorf("%s:%d: empty reason for %s", path, n, r.Test)
		}
		for _, m := range r.Modes {
			switch m {
			case "*", "normal", "race", "authority", "authority-race":
			default:
				return nil, fmt.Errorf("%s:%d: unknown mode %q", path, n, m)
			}
		}
		p.rules[r.Test] = append(p.rules[r.Test], r)
	}
	return p, sc.Err()
}

// allows returns the matching rule, or an explanation of why none matched.
func (p *skipPolicy) allows(mode, test, output string) (*skipRule, string) {
	rs := p.rules[test]
	if len(rs) == 0 {
		return nil, "not in the skip policy"
	}
	for i, r := range rs {
		modeOK := false
		for _, m := range r.Modes {
			modeOK = modeOK || m == "*" || m == mode
		}
		if !modeOK {
			continue
		}
		if strings.Contains(output, r.Reason) {
			return &rs[i], ""
		}
	}
	return nil, fmt.Sprintf("the skip policy has no rule for mode %s with the printed reason", mode)
}

var skipMsg = regexp.MustCompile(`^\s+\S+\.go:\d+: (.*)$`)

// skipReason extracts the message(s) a skipped test printed before its SKIP line.
func skipReason(out string) string {
	var msgs []string
	for _, l := range strings.Split(out, "\n") {
		if m := skipMsg.FindStringSubmatch(l); m != nil {
			msgs = append(msgs, m[1])
		}
	}
	if len(msgs) > 3 {
		msgs = msgs[len(msgs)-3:]
	}
	return strings.Join(msgs, " | ")
}

// loadBaseline reads predecessor outcomes: a t1run evidence file, or lines such as "--- PASS: TestX 0.07" /
// "PASS TestX" (status, then name).
func loadBaseline(path string) (map[string]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	m := map[string]string{}
	var ev evidence
	if json.Unmarshal(b, &ev) == nil && len(ev.Results) > 0 {
		for _, r := range ev.Results {
			m[r.Test] = r.Status
		}
		return m, nil
	}
	line := regexp.MustCompile(`(?i)\b(PASS|FAIL|SKIP)\b:?\s+(\S+)`)
	for _, l := range strings.Split(string(b), "\n") {
		if mm := line.FindStringSubmatch(l); mm != nil && testName.MatchString(mm[2]) {
			m[mm[2]] = strings.ToLower(mm[1])
		}
	}
	if len(m) == 0 {
		return nil, fmt.Errorf("%s: no per-test outcomes", path)
	}
	return m, nil
}

// loadAcks reads TSV lines: KIND<TAB>TEST<TAB>REASON, KIND one of removed, pass-to-skip, prior-failure.
func loadAcks(path string) (map[string]string, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	m := map[string]string{}
	for i, l := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(l) == "" || strings.HasPrefix(l, "#") {
			continue
		}
		c := strings.SplitN(l, "\t", 3)
		if len(c) < 3 || strings.TrimSpace(c[2]) == "" || !testName.MatchString(c[1]) {
			return nil, fmt.Errorf("%s:%d: want KIND<TAB>TEST<TAB>REASON", path, i+1)
		}
		switch c[0] {
		case "removed", "pass-to-skip", "prior-failure":
		default:
			return nil, fmt.Errorf("%s:%d: unknown kind %q", path, i+1, c[0])
		}
		m[c[0]+" "+c[1]] = c[2]
	}
	return m, nil
}

type baselineDiff struct {
	Removed    []string `json:"removed,omitempty"`
	Added      []string `json:"added,omitempty"`
	PassToSkip []string `json:"pass_to_skip,omitempty"`
	SkipToPass []string `json:"skip_to_pass,omitempty"`
	Compared   int      `json:"compared"`
}

func compareBaseline(base map[string]string, inventory []string, results map[string]*result) baselineDiff {
	var d baselineDiff
	inv := map[string]bool{}
	for _, t := range inventory {
		inv[t] = true
		if _, ok := base[t]; !ok {
			d.Added = append(d.Added, t)
		}
	}
	for t, st := range base {
		if !inv[t] {
			d.Removed = append(d.Removed, t)
			continue
		}
		r := results[t]
		if r == nil {
			continue
		}
		d.Compared++
		switch {
		case st == "pass" && r.Status == "skip":
			d.PassToSkip = append(d.PassToSkip, t)
		case st == "skip" && r.Status == "pass":
			d.SkipToPass = append(d.SkipToPass, t)
		}
	}
	sort.Strings(d.Removed)
	sort.Strings(d.PassToSkip)
	sort.Strings(d.SkipToPass)
	return d
}
