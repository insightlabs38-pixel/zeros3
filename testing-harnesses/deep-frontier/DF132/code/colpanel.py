#!/usr/bin/env python3
"""colpanel.py OUT.go: DF125's s3panel plus -lane col, the retained-collection lifecycle. Epoch e stores every member of
release e of every family under rel/<family>/<e>/ and deletes release e-keep; then online maintenance converges, three quiet
days are simulated and everything left is read back by SHA-256 (cold server and page cache; whole and 4 KiB ranges)."""
import sys, pathlib
s = (pathlib.Path(__file__).resolve().parents[2] / "DF125/code/s3panel/main.go").read_text()
a = '	hist, tree := loadCorpus(*corpus)\n'; assert s.count(a) == 1
s = s.replace(a, '	var hist, tree []family\n	if *lane != "col" {\n		hist, tree = loadCorpus(*corpus)\n	}\n')
a = '	} else if *lane == "serve" {\n'; assert s.count(a) == 1
s = s.replace(a, '	} else if *lane == "col" {\n		colLane(emit, *corpus, *keep)\n' + a)
s += '''
func colLane(emit func(map[string]any), corpus string, keep int) {
	rels := map[string]map[string]string{} // release -> key -> file
	must(filepath.Walk(corpus, func(p string, fi os.FileInfo, err error) error {
		if err == nil && fi.Mode().IsRegular() && strings.Count(strings.TrimPrefix(p, corpus), "/") > 2 {
			f := strings.SplitN(strings.TrimPrefix(p, corpus+"/"), "/", 3)
			if rels[f[1]] == nil {
				rels[f[1]] = map[string]string{}
			}
			rels[f[1]]["rel/"+f[0]+"/"+f[1]+"/"+f[2]] = p
		}
		return err
	}))
	var names []string
	for n := range rels {
		names = append(names, n)
	}
	sort.Strings(names)
	cur, body := map[string]obj{}, rangeOracle{}
	for e, n := range names {
		var ks []string
		for k := range rels[n] {
			ks = append(ks, k)
		}
		sort.Strings(ks)
		os_ := make([]obj, len(ks))
		bs := make([][]byte, len(ks))
		par(4, len(ks), func(i int) {
			b, err := os.ReadFile(rels[n][ks[i]])
			must(err)
			bs[i] = b
			os_[i], err = put(ks[i], b)
			must(err)
		})
		for i, k := range ks {
			cur[k], body[k] = os_[i], bs[i]
		}
		if e >= keep {
			for k := range rels[names[e-keep]] {
				must(del(k))
				delete(cur, k)
				delete(body, k)
			}
		}
		u := srv.usage()
		t := time.Now()
		converge()
		c, w := srv.usage().cpu-u.cpu, srv.usage().hwm
		q := quiet()
		var live int64
		var keys []string
		for k, b := range body {
			live += int64(len(b))
			keys = append(keys, k)
		}
		sort.Strings(keys)
		s := time.Since(t).Seconds()
		srv.stop()
		dropCaches()
		srv.start()
		cold := readAll(keys, cur, 1)
		warm := readAll(keys, cur, 1)
		rng := readRanges(rand.New(rand.NewSource(1)), keys, body, 1000, 4096, 1)
		sort.Float64s(cold)
		sort.Float64s(warm)
		sort.Float64s(rng)
		sm := func(d []float64) (x float64) {
			for _, v := range d {
				x += v
			}
			return x * 1e3
		}
		emit(map[string]any{"col": e, "objects": len(keys), "logical": live, "alloc": allocBy(srv.store), "maint_s": s, "maint_cpu": c + q["cpu"].(float64),
			"hwm": max(w, srv.usage().hwm), "cold_ms": sm(cold), "cold_p50": pct(cold, .5), "cold_p99": pct(cold, .99), "warm_ms": sm(warm), "warm_p99": pct(warm, .99), "range_ms": sm(rng), "range_p99": pct(rng, .99), "rss_read": srv.usage().hwm})
	}
}
'''
open(sys.argv[1], "w").write(s)
