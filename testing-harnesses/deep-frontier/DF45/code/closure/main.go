// Research: per-kind static producer closure (CHA over go/types) of the DF24 plan cache.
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
	cuts := flag.String("cut", "", "comma-separated decl names not followed")
	verbose := flag.String("v", "", "kind to list")
	rootFlag := flag.String("root", "", "explicit roots (kind X)")
	hub := flag.String("hub", "", "kind to rank hubs of")
	why := flag.String("why", "", "K:decl path")
	flag.Parse()
	if *why != "" {
		WhyKind, Why = (*why)[0], (*why)[2:]
	}
	if *hub != "" {
		HubKind = (*hub)[0]
	}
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
	if *rootFlag != "" {
		extra['X'] = strings.Split(*rootFlag, ",")
	}
	res, n, err := prodClosures(src, extra, cut)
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
		fmt.Printf("%c\t%d/%d\t%s\t%s\n", k, len(c.Decls), n, hex.EncodeToString(c.Sum[:8]), strings.Join(c.Roots, " "))
		if *verbose == string(rune(k)) {
			fmt.Fprintln(os.Stderr, strings.Join(c.Decls, "\n"))
		}
	}
}
