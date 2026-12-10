package main

// Seeded mutant generation for the detection study. Each mutant is one small edit to one production function
// that the coverage map says at least one root test executed (a mutant in code no test runs measures nothing).
// Operators: relational flip (< <= > >= == !=), condition negation, an error check that never fires, an integer
// literal off by one, and deletion of a call statement. Sites are drawn uniformly by a seeded generator over the
// candidate sites; a mutant that does not compile is replaced by the next draw (gofmt-valid output is checked
// here; compilation by the caller). Output: one unified diff per mutant plus a manifest.

import (
	"bytes"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"strings"
)

type site struct {
	fn   string // decl key
	op   string
	pos  token.Pos
	end  token.Pos
	repl string
	desc string
}

func cmdMutate(args []string) {
	fs := flag.NewFlagSet("mutate", flag.ExitOnError)
	root := fs.String("root", ".", "package directory (zeros3.go is mutated)")
	cmf := fs.String("covmap", "", "coverage map: candidate functions are those some test executed")
	seed := fs.Uint64("seed", 1, "generator seed")
	n := fs.Int("n", 10, "mutants to produce")
	skip := fs.Int("skip", 0, "draws to discard first (a disjoint second set from the same seed)")
	out := fs.String("out", "", "output directory")
	fs.Parse(args)
	src, err := os.ReadFile(filepath.Join(*root, "zeros3.go"))
	must2(err)
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, "zeros3.go", src, parser.SkipObjectResolution)
	must2(err)
	executed := map[string]bool{}
	if *cmf != "" {
		var cm covMap
		b, err := os.ReadFile(*cmf)
		must2(err)
		must2(jsonUnmarshal(b, &cm))
		for _, ks := range cm.Tests {
			for _, k := range ks {
				executed[k] = true
			}
		}
	}
	var sites []site
	for _, d := range f.Decls {
		fd, ok := d.(*ast.FuncDecl)
		if !ok || fd.Body == nil {
			continue
		}
		key := "func " + fd.Name.Name
		if r := recvName(fd); r != "" {
			key = "method " + r + "." + fd.Name.Name
		}
		if len(executed) > 0 && !executed[key] {
			continue
		}
		sites = append(sites, sitesIn(fset, src, key, fd.Body)...)
	}
	sort.SliceStable(sites, func(i, j int) bool { return sites[i].pos < sites[j].pos })
	rng := rand.New(rand.NewPCG(*seed, 0x26f26))
	// operators in rotation, a uniform site within each: every operator is represented whatever its site count
	ops := []string{"relflip", "negate", "errdrop", "offbyone", "calldel"}
	byOp := map[string][]site{}
	for _, s := range sites {
		byOp[s.op] = append(byOp[s.op], s)
	}
	must2(os.MkdirAll(*out, 0o755))
	var manifest []string
	made, drawn := 0, 0
	usedFn := map[string]bool{}
	for k := 0; made < *n && k < 100000; k++ {
		cand := byOp[ops[k%len(ops)]]
		if len(cand) == 0 {
			continue
		}
		s := cand[rng.IntN(len(cand))]
		if usedFn[s.fn] { // one mutant per function: independent faults
			continue
		}
		drawn++
		if drawn <= *skip {
			usedFn[s.fn] = true
			continue
		}
		a, b := fset.Position(s.pos).Offset, fset.Position(s.end).Offset
		mut := append(append(append([]byte{}, src[:a]...), []byte(s.repl)...), src[b:]...)
		if _, err := parser.ParseFile(token.NewFileSet(), "m.go", mut, parser.SkipObjectResolution); err != nil {
			continue
		}
		name := fmt.Sprintf("H%02d", made+1)
		diff := unifiedDiff(src, mut)
		if diff == "" {
			continue
		}
		must2(os.WriteFile(filepath.Join(*out, name+".diff"), []byte(diff), 0o644))
		line := fset.Position(s.pos).Line
		manifest = append(manifest, fmt.Sprintf("%s\t%s\t%s\tzeros3.go:%d\t%s", name, s.op, s.fn, line, s.desc))
		usedFn[s.fn] = true
		made++
	}
	_ = sort.Strings
	writeLines(filepath.Join(*out, "MANIFEST.tsv"), append([]string{fmt.Sprintf("# seed %d skip %d: %d candidate sites in executed functions; name, operator, function, site, edit", *seed, *skip, len(sites))}, manifest...))
	fmt.Printf("%d mutants from %d sites\n", made, len(sites))
}

func sitesIn(fset *token.FileSet, src []byte, key string, body *ast.BlockStmt) []site {
	var out []site
	text := func(n ast.Node) string {
		return string(src[fset.Position(n.Pos()).Offset:fset.Position(n.End()).Offset])
	}
	flip := map[token.Token]token.Token{token.LSS: token.LEQ, token.LEQ: token.LSS, token.GTR: token.GEQ, token.GEQ: token.GTR, token.EQL: token.NEQ, token.NEQ: token.EQL}
	ast.Inspect(body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.FuncLit:
			return true
		case *ast.BinaryExpr:
			if t, ok := flip[x.Op]; ok {
				// error checks are mutated by the err operator instead; nil comparisons flip too often into crashes
				if id, ok := x.Y.(*ast.Ident); ok && id.Name == "nil" {
					return true
				}
				out = append(out, site{key, "relflip", x.OpPos, x.OpPos + token.Pos(len(x.Op.String())), t.String(), x.Op.String() + " -> " + t.String()})
			}
		case *ast.IfStmt:
			cond := text(x.Cond)
			if be, ok := x.Cond.(*ast.BinaryExpr); ok && be.Op == token.NEQ {
				if l, ok := be.X.(*ast.Ident); ok && l.Name == "err" {
					if r, ok := be.Y.(*ast.Ident); ok && r.Name == "nil" {
						out = append(out, site{key, "errdrop", x.Cond.Pos(), x.Cond.End(), "false && " + cond, "error check never fires: " + cond})
						return true
					}
				}
			}
			if len(cond) < 200 {
				out = append(out, site{key, "negate", x.Cond.Pos(), x.Cond.End(), "!(" + cond + ")", "negated: " + cond})
			}
		case *ast.BasicLit:
			if x.Kind == token.INT && x.Value != "0" && !strings.HasPrefix(x.Value, "0x") && len(x.Value) < 6 {
				out = append(out, site{key, "offbyone", x.Pos(), x.End(), "(" + x.Value + " + 1)", x.Value + " -> " + x.Value + "+1"})
			}
		case *ast.ExprStmt:
			if c, ok := x.X.(*ast.CallExpr); ok {
				t := text(c)
				if len(t) < 160 && !strings.Contains(t, "\n") && !strings.HasPrefix(t, "panic(") {
					out = append(out, site{key, "calldel", x.Pos(), x.End(), "_ = 0 // F26 mutant: deleted call", "deleted call: " + t})
				}
			}
		}
		return true
	})
	return out
}

// unifiedDiff runs diff -u on the two versions (a/zeros3.go b/zeros3.go), as git apply and patch -p1 take it.
func unifiedDiff(a, b []byte) string {
	d, err := os.MkdirTemp("", "f26mut")
	if err != nil {
		return ""
	}
	defer os.RemoveAll(d)
	os.MkdirAll(filepath.Join(d, "a"), 0o755)
	os.MkdirAll(filepath.Join(d, "b"), 0o755)
	os.WriteFile(filepath.Join(d, "a", "zeros3.go"), a, 0o644)
	os.WriteFile(filepath.Join(d, "b", "zeros3.go"), b, 0o644)
	cmd := exec.Command("diff", "-u", "a/zeros3.go", "b/zeros3.go")
	cmd.Dir = d
	var o bytes.Buffer
	cmd.Stdout = &o
	cmd.Run()
	return o.String()
}
