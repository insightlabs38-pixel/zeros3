// Command f26q holds the F26 qualification tools: static and dynamic test selection, receipts, shards and
// aggregation. Every selection fails closed: a test the evidence does not cover is selected.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
)

func die(f string, a ...any) {
	fmt.Fprintf(os.Stderr, "f26q: "+f+"\n", a...)
	os.Exit(2)
}

func readLines(p string) []string {
	f, err := os.Open(p)
	if err != nil {
		die("%v", err)
	}
	defer f.Close()
	var out []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<26)
	for sc.Scan() {
		if s := strings.TrimSpace(sc.Text()); s != "" && !strings.HasPrefix(s, "#") {
			out = append(out, s)
		}
	}
	return out
}

func writeLines(p string, xs []string) {
	if err := os.WriteFile(p, []byte(strings.Join(xs, "\n")+"\n"), 0o644); err != nil {
		die("%v", err)
	}
}

func writeJSON(p string, v any) {
	b, _ := json.MarshalIndent(v, "", " ")
	if p == "-" || p == "" {
		os.Stdout.Write(append(b, '\n'))
		return
	}
	if err := os.WriteFile(p, append(b, '\n'), 0o644); err != nil {
		die("%v", err)
	}
}

func main() {
	if len(os.Args) < 2 {
		die("usage: f26q hookcond|authsel|impact|covmap|plan|receipt|aggregate|mutate ...")
	}
	cmd, args := os.Args[1], os.Args[2:]
	switch cmd {
	case "hookcond":
		cmdHookcond(args)
	case "authsel":
		cmdAuthsel(args)
	case "impact":
		cmdImpact(args)
	case "covmap":
		cmdCovmap(args)
	case "plan":
		cmdPlan(args)
	case "receipt":
		cmdReceipt(args)
	case "aggregate":
		cmdAggregate(args)
	case "mutate":
		cmdMutate(args)
	default:
		die("unknown command %q", cmd)
	}
}

// hookcond: top-level tests whose own test code (closure over _test.go declarations) reaches a sentinel name.
func cmdHookcond(args []string) {
	fs := flag.NewFlagSet("hookcond", flag.ExitOnError)
	root := fs.String("root", ".", "package directory")
	sent := fs.String("sentinels", "g1On,g1Retiring,authCommitHook,retiredChunks,retiredNote,g1ForTest,g1Install", "comma-separated names")
	excl := fs.String("exclude", "fixtureImage,g1CDCSpecific,g1ProbeMark,g1ProbeDump,g1Shadow,TestMain", "test helpers not followed")
	fs.Parse(args)
	excludedHelper := map[string]bool{}
	for _, s := range strings.Split(*excl, ",") {
		excludedHelper[s] = true
	}
	m, err := loadPkg(*root)
	if err != nil {
		die("%v", err)
	}
	isSent := map[string]bool{}
	for _, s := range strings.Split(*sent, ",") {
		isSent[s] = true
	}
	// declarations that mention a sentinel directly
	direct := map[*decl]bool{}
	for _, d := range m.Decls {
		if !d.Test {
			continue
		}
		for _, r := range d.Refs {
			if isSent[r] {
				direct[d] = true
			}
		}
	}
	var out []string
	for _, t := range m.topTests() {
		c := m.closure([]*decl{t}, func(d *decl) bool { return d.Test && !excludedHelper[d.Name] })
		for d := range c {
			if direct[d] {
				out = append(out, t.Name)
				break
			}
		}
	}
	sort.Strings(out)
	for _, s := range out {
		fmt.Println(s)
	}
}

// The default exclusions are helpers whose hook dependence is an accepted equivalence, not a behaviour change:
// fixtureImage builds the image in place under the hook and clones a cached image otherwise, and the fixture
// cache's contract (T1) is that the two are identical stores; g1CDCSpecific only sets g1Exempt, which only the
// hooks read; g1ProbeMark/g1ProbeDump/g1Shadow are the probe itself. With -sentinels Kill,CommandContext and
// -exclude f26SelfKill,TestMain the same command lists the tests that kill processes, whose coverage a
// SIGKILLed child would lose (opaque to the coverage map).

type probeLine struct {
	Run      string `json:"run"`
	Root     string `json:"root"`
	Exit     int    `json:"exit"`
	Calls    int64  `json:"calls"`
	Active   int64  `json:"active"`
	Shadow   int64  `json:"shadow"`
	Touched  int64  `json:"touched"`
	Failed   int64  `json:"failed"`
	Retiring bool   `json:"retiring"`
}

// namesOfRun turns a t1run -test.run expression ^(A|B|C)$ into its names; anything else yields nil.
func namesOfRun(re string) []string {
	if !strings.HasPrefix(re, "^(") || !strings.HasSuffix(re, ")$") {
		return nil
	}
	body := re[2 : len(re)-2]
	if strings.ContainsAny(body, `()[]*+?.\{}^$`) {
		return nil
	}
	return strings.Split(body, "|")
}

// authsel: the authority hook lane needed after a default-mode lane ran with the shadow hook.
func cmdAuthsel(args []string) {
	fs := flag.NewFlagSet("authsel", flag.ExitOnError)
	all := fs.String("tests", "", "file: every test the authority hook lane would run (incumbent selection)")
	hook := fs.String("hookcond", "", "file: tests whose code branches on the hook (always selected)")
	out := fs.String("out", "", "write the selected test names here")
	stats := fs.String("stats", "", "write a JSON summary here")
	fs.Parse(args)
	shadowFiles := fs.Args()
	tests := readLines(*all)
	hc := map[string]bool{}
	if *hook != "" {
		for _, s := range readLines(*hook) {
			hc[s] = true
		}
	}
	seen := map[string]int{}        // test -> processes observed with exit 0
	relevant := map[string]string{} // test -> why it is selected
	for _, p := range shadowFiles {
		for _, l := range readLines(p) {
			var pl probeLine
			if err := json.Unmarshal([]byte(l), &pl); err != nil {
				die("%s: %v", p, err)
			}
			names := namesOfRun(pl.Root)
			if pl.Root == "" {
				continue // the -test.list invocation
			}
			if names == nil {
				die("%s: cannot attribute root %q", p, pl.Root)
			}
			act := pl.Active > 0 || pl.Shadow > 0 || pl.Touched > 0 || pl.Failed > 0 || pl.Retiring
			for _, n := range names {
				if pl.Exit == 0 && pl.Run == pl.Root {
					seen[n]++
				}
				if act {
					if pl.Run == pl.Root {
						relevant[n] = "hook would act"
					} else if relevant[n] == "" {
						relevant[n] = "hook would act in a child process"
					}
				}
			}
		}
	}
	var sel []string
	why := map[string]int{}
	for _, t := range tests {
		r := relevant[t]
		switch {
		case r != "":
		case hc[t]:
			r = "test code branches on the hook"
		case seen[t] == 0:
			r = "no completed shadow observation"
		}
		if r != "" {
			sel = append(sel, t)
			why[r]++
		}
	}
	if *out != "" {
		writeLines(*out, sel)
	}
	writeJSON(*stats, map[string]any{"candidates": len(tests), "selected": len(sel), "inert": len(tests) - len(sel), "why": why})
}

func jsonUnmarshal(b []byte, v any) error { return json.Unmarshal(b, v) }
