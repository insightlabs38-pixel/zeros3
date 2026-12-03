// funcdiff lists root *_test.go functions that changed between two revisions of a git repository.
// It is a screen, not a verdict: every "modified" row is read by hand.
//
//	go run . -repo DIR OLD NEW > rows.tsv
//
// Columns: func, kind, status, old_file, new_file, old_lines, new_lines, fail_calls old->new,
// skip_calls old->new, changed_lines (line-multiset symmetric difference of the gofmt'd bodies).
package main

import (
	"bytes"
	"crypto/sha256"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/printer"
	"go/token"
	"os"
	"os/exec"
	"regexp"
	"sort"
	"strings"
)

type fn struct {
	file, src    string
	lines        int
	fails, skips int
	hash         [32]byte
}

var rootTest = regexp.MustCompile(`^[^/]*_test\.go$`)
var failRe = regexp.MustCompile(`\.(Fatal|Fatalf|Error|Errorf|Fail|FailNow)\(`)
var skipRe = regexp.MustCompile(`\.(Skip|Skipf|SkipNow)\(`)

func git(repo string, args ...string) []byte {
	cmd := exec.Command("git", append([]string{"-C", repo}, args...)...)
	out, err := cmd.Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, "git", args, err)
		os.Exit(2)
	}
	return out
}

func load(repo, rev string) map[string]fn {
	m := map[string]fn{}
	for _, f := range strings.Fields(string(git(repo, "ls-tree", "--name-only", rev))) {
		if !rootTest.MatchString(f) {
			continue
		}
		src := git(repo, "show", rev+":"+f)
		fset := token.NewFileSet()
		af, err := parser.ParseFile(fset, f, src, parser.ParseComments)
		if err != nil {
			fmt.Fprintln(os.Stderr, "parse", rev, f, err)
			continue
		}
		tag := ""
		for _, cg := range af.Comments {
			for _, c := range cg.List {
				if strings.HasPrefix(c.Text, "//go:build ") && c.Pos() < af.Package {
					tag = strings.TrimPrefix(c.Text, "//go:build ")
				}
			}
		}
		for _, d := range af.Decls {
			fd, ok := d.(*ast.FuncDecl)
			if !ok {
				continue
			}
			name := fd.Name.Name
			if fd.Recv != nil && len(fd.Recv.List) > 0 {
				var b bytes.Buffer
				printer.Fprint(&b, fset, fd.Recv.List[0].Type)
				name = "(" + b.String() + ")." + name
			}
			if tag != "" {
				name += " [" + tag + "]"
			}
			var b bytes.Buffer
			fd.Doc = nil
			(&printer.Config{Mode: printer.UseSpaces | printer.TabIndent, Tabwidth: 8}).Fprint(&b, fset, fd)
			s := b.String()
			m[name] = fn{file: f, src: s, lines: strings.Count(s, "\n") + 1,
				fails: len(failRe.FindAllString(s, -1)), skips: len(skipRe.FindAllString(s, -1)), hash: sha256.Sum256(b.Bytes())}
		}
	}
	return m
}

func kind(n string) string {
	for _, p := range []string{"Test", "Fuzz", "Benchmark", "Example"} {
		if strings.HasPrefix(n, p) {
			return p
		}
	}
	return "helper"
}

func changed(a, b string) int {
	cnt := map[string]int{}
	for _, l := range strings.Split(a, "\n") {
		cnt[strings.TrimSpace(l)]++
	}
	for _, l := range strings.Split(b, "\n") {
		cnt[strings.TrimSpace(l)]--
	}
	n := 0
	for _, v := range cnt {
		if v < 0 {
			v = -v
		}
		n += v
	}
	return n
}

func main() {
	repo := flag.String("repo", ".", "git repository")
	dump := flag.String("dump", "", "print old and new source of this function and exit")
	flag.Parse()
	oldRev, newRev := flag.Arg(0), flag.Arg(1)
	o, n := load(*repo, oldRev), load(*repo, newRev)
	if *dump != "" {
		fmt.Printf("=== %s %s (%s)\n%s\n=== %s %s (%s)\n%s\n", oldRev, *dump, o[*dump].file, o[*dump].src, newRev, *dump, n[*dump].file, n[*dump].src)
		return
	}
	var names []string
	seen := map[string]bool{}
	for k := range o {
		names, seen[k] = append(names, k), true
	}
	for k := range n {
		if !seen[k] {
			names = append(names, k)
		}
	}
	sort.Strings(names)
	fmt.Println("func\tkind\tstatus\told_file\tnew_file\told_lines\tnew_lines\tfails\tskips\tchanged_lines")
	for _, k := range names {
		a, ina := o[k]
		b, inb := n[k]
		st := ""
		switch {
		case ina && !inb:
			st = "removed"
		case !ina && inb:
			st = "added"
		case a.hash != b.hash:
			st = "modified"
		case a.file != b.file:
			st = "moved"
		default:
			continue
		}
		fmt.Printf("%s\t%s\t%s\t%s\t%s\t%d\t%d\t%d->%d\t%d->%d\t%d\n", k, kind(k), st, a.file, b.file, a.lines, b.lines, a.fails, b.fails, a.skips, b.skips, changed(a.src, b.src))
	}
}
