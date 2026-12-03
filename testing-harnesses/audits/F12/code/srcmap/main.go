// f12srcmap: read-only structural inventory of zeros3.go (F12 audit).
// Usage: go run . -src /path/to/zeros3.go -out DIR
// Writes funcs.tsv, globals.tsv, env.tsv, sections.tsv, calls.tsv (caller->callee, same file only).
package main

import (
	"bufio"
	"flag"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

type section struct {
	line  int
	title string
}

func main() {
	src := flag.String("src", "zeros3.go", "source file")
	out := flag.String("out", ".", "output dir")
	refs := flag.String("refs", "", "refs mode: package dir; writes refs.tsv to -out")
	flag.Parse()
	if *refs != "" {
		runRefs(*refs, filepath.Join(*out, "refs.tsv"))
		return
	}
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, *src, nil, parser.ParseComments)
	if err != nil {
		panic(err)
	}
	secs := readSections(*src)
	secOf := func(line int) string {
		i := sort.Search(len(secs), func(i int) bool { return secs[i].line > line }) - 1
		if i < 0 {
			return "0"
		}
		return secs[i].title
	}
	must := func(name string) *bufio.Writer {
		fh, err := os.Create(filepath.Join(*out, name))
		if err != nil {
			panic(err)
		}
		return bufio.NewWriter(fh)
	}
	fw := must("funcs.tsv")
	gw := must("globals.tsv")
	ew := must("env.tsv")
	cw := must("calls.tsv")
	sw := must("sections.tsv")
	fmt.Fprintln(fw, "name\trecv\tstart\tend\tlines\tstmts\tmaxdepth\tsection")
	fmt.Fprintln(gw, "name\tline\tkind\ttype\tsection")
	fmt.Fprintln(ew, "var\tline\tfunc\tsection")
	fmt.Fprintln(cw, "caller\tcallee")
	declared := map[string]bool{}
	for _, d := range f.Decls {
		if fd, ok := d.(*ast.FuncDecl); ok {
			declared[fd.Name.Name] = true
		}
	}
	secLines := map[string]int{}
	for _, d := range f.Decls {
		switch x := d.(type) {
		case *ast.FuncDecl:
			s, e := fset.Position(x.Pos()).Line, fset.Position(x.End()).Line
			recv := ""
			if x.Recv != nil && len(x.Recv.List) > 0 {
				recv = typeString(x.Recv.List[0].Type)
			}
			stmts, depth := 0, 0
			if x.Body != nil {
				ast.Inspect(x.Body, func(n ast.Node) bool {
					if _, ok := n.(ast.Stmt); ok {
						stmts++
					}
					return true
				})
				depth = maxDepth(x.Body, 0)
			}
			name := x.Name.Name
			if recv != "" {
				name = recv + "." + name
			}
			fmt.Fprintf(fw, "%s\t%s\t%d\t%d\t%d\t%d\t%d\t%s\n", name, recv, s, e, e-s+1, stmts, depth, secOf(s))
			secLines[secOf(s)] += e - s + 1
			seen := map[string]bool{}
			if x.Body != nil {
				ast.Inspect(x.Body, func(n ast.Node) bool {
					ce, ok := n.(*ast.CallExpr)
					if !ok {
						return true
					}
					var callee string
					switch fn := ce.Fun.(type) {
					case *ast.Ident:
						if declared[fn.Name] {
							callee = fn.Name
						}
					case *ast.SelectorExpr:
						if id, ok := fn.X.(*ast.Ident); ok && (id.Name == "os") && fn.Sel.Name == "Getenv" || fn.Sel.Name == "LookupEnv" {
							if len(ce.Args) == 1 {
								if bl, ok := ce.Args[0].(*ast.BasicLit); ok {
									v, _ := strconv.Unquote(bl.Value)
									fmt.Fprintf(ew, "%s\t%d\t%s\t%s\n", v, fset.Position(ce.Pos()).Line, name, secOf(s))
								} else if id2, ok := ce.Args[0].(*ast.Ident); ok {
									fmt.Fprintf(ew, "<%s>\t%d\t%s\t%s\n", id2.Name, fset.Position(ce.Pos()).Line, name, secOf(s))
								}
							}
						}
						callee = "." + fn.Sel.Name
					}
					if callee != "" && !seen[callee] {
						seen[callee] = true
						fmt.Fprintf(cw, "%s\t%s\n", name, callee)
					}
					return true
				})
			}
		case *ast.GenDecl:
			if x.Tok != token.VAR {
				continue
			}
			for _, sp := range x.Specs {
				vs := sp.(*ast.ValueSpec)
				for i, n := range vs.Names {
					kind := "value"
					typ := ""
					if vs.Type != nil {
						typ = typeString(vs.Type)
						if _, ok := vs.Type.(*ast.FuncType); ok {
							kind = "func-hook"
						}
					}
					if i < len(vs.Values) {
						switch v := vs.Values[i].(type) {
						case *ast.FuncLit:
							kind = "func-hook"
						case *ast.CallExpr:
							kind = "init-call"
							typ = typ + " " + exprHead(v.Fun)
						case *ast.CompositeLit:
							kind = "composite"
							if typ == "" {
								typ = typeString(v.Type)
							}
						case *ast.Ident:
							kind = "alias:" + v.Name
						}
					}
					if strings.Contains(typ, "sync.") || strings.Contains(typ, "atomic.") {
						kind = "sync"
					}
					fmt.Fprintf(gw, "%s\t%d\t%s\t%s\t%s\n", n.Name, fset.Position(n.Pos()).Line, kind, typ, secOf(fset.Position(n.Pos()).Line))
				}
			}
		}
	}
	fmt.Fprintln(sw, "line\ttitle\tfunc_lines")
	for _, s := range secs {
		fmt.Fprintf(sw, "%d\t%s\t%d\n", s.line, s.title, secLines[s.title])
	}
	for _, w := range []*bufio.Writer{fw, gw, ew, cw, sw} {
		w.Flush()
	}
}

func readSections(path string) []section {
	fh, err := os.Open(path)
	if err != nil {
		panic(err)
	}
	defer fh.Close()
	sc := bufio.NewScanner(fh)
	sc.Buffer(make([]byte, 1<<20), 1<<24)
	re := regexp.MustCompile(`^// ([0-9]+[a-z0-9-]*\.|Test-only|Strict fast|Source map)`)
	var out []section
	prevRule := false
	ln := 0
	for sc.Scan() {
		ln++
		t := sc.Text()
		if prevRule && re.MatchString(t) {
			title := strings.TrimPrefix(t, "// ")
			if len(title) > 60 {
				title = title[:60]
			}
			out = append(out, section{ln, title})
		}
		prevRule = strings.HasPrefix(t, "// =====")
	}
	return out
}

func maxDepth(n ast.Node, d int) int {
	m := d
	ast.Inspect(n, func(c ast.Node) bool {
		if c == n {
			return true
		}
		switch c.(type) {
		case *ast.BlockStmt:
			if x := maxDepth(c, d+1); x > m {
				m = x
			}
			return false
		case *ast.FuncLit:
			return true
		}
		return true
	})
	return m
}

func exprHead(e ast.Expr) string {
	switch x := e.(type) {
	case *ast.Ident:
		return x.Name
	case *ast.SelectorExpr:
		return exprHead(x.X) + "." + x.Sel.Name
	case *ast.IndexExpr:
		return exprHead(x.X)
	}
	return fmt.Sprintf("%T", e)
}

func typeString(e ast.Expr) string {
	switch x := e.(type) {
	case nil:
		return ""
	case *ast.Ident:
		return x.Name
	case *ast.StarExpr:
		return "*" + typeString(x.X)
	case *ast.SelectorExpr:
		return typeString(x.X) + "." + x.Sel.Name
	case *ast.ArrayType:
		return "[]" + typeString(x.Elt)
	case *ast.MapType:
		return "map[" + typeString(x.Key) + "]" + typeString(x.Value)
	case *ast.FuncType:
		return "func"
	case *ast.IndexExpr:
		return typeString(x.X) + "[" + typeString(x.Index) + "]"
	case *ast.ChanType:
		return "chan " + typeString(x.Value)
	case *ast.InterfaceType:
		return "interface"
	case *ast.StructType:
		return "struct"
	}
	return fmt.Sprintf("%T", e)
}
