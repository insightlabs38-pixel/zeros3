// Research: per-kind static producer closure of the DF24 plan cache over a zeros3.go revision.
package main

import (
	"encoding/hex"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
)

func main() {
	cuts := flag.String("cut", "", "comma-separated declarations not entered (T.* for a receiver type, I.m for an interface method)")
	verbose := flag.String("v", "", "kinds whose declarations and escapes to list on stderr")
	roots := flag.String("root", "", "extra roots for every kind")
	flag.Parse()
	src, err := os.ReadFile(flag.Arg(0))
	if err != nil {
		panic(err)
	}
	cut := map[string]bool{}
	for _, c := range strings.Split(*cuts, ",") {
		if c != "" {
			cut[c] = true
		}
	}
	extra := map[byte][]string{}
	if *roots != "" {
		extra['*'] = strings.Split(*roots, ",")
	}
	res, n, err := prodAnalyze(src, extra, cut)
	if err != nil {
		panic(err)
	}
	var ks []int
	for k := range res {
		ks = append(ks, int(k))
	}
	sort.Ints(ks)
	for _, k := range ks {
		c := res[byte(k)]
		fmt.Printf("%c\t%d/%d\t%s\t%d\t%s\n", k, len(c.Decls), n, hex.EncodeToString(c.Sum[:8]), len(c.Escaped), strings.Join(c.Roots, " "))
		if strings.ContainsRune(*verbose, rune(k)) {
			for _, d := range c.Decls {
				fmt.Fprintf(os.Stderr, "%c %s\n", k, d)
			}
			for _, e := range c.Cut {
				fmt.Fprintf(os.Stderr, "%c cut %s\n", k, e)
			}
			for _, e := range c.Escaped {
				fmt.Fprintf(os.Stderr, "%c escaped %s\n", k, e)
			}
		}
	}
}
