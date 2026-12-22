#!/usr/bin/env python3
"""mklab.py TREE: install DF129's lifecycle lab in TREE with DF138's additions (quiet period, kept store, dump)"""
import sys,re
T=sys.argv[1]
s=open(T+'/testing-harnesses/deep-frontier/DF129/code/zeros3_df129lab_test.go.txt').read()
def rep(a,b):
    global s
    assert s.count(a)==1,(s.count(a),a); s=s.replace(a,b)
rep('''	switch scen {
	case "bulk":''','''	switch scen {
	case "import": // the whole history arrives before the first plan
		x := at(0)
		for _, y := range ev {
			for k, b := range y.put {
				x.put[k] = b
			}
		}
		ev = []df129Ev{x}
	case "bulk":''')
rep('''	dir := filepath.Join(t.TempDir(), "store")''','''	dir := filepath.Join(t.TempDir(), "store")
	if d := os.Getenv("DF138_STORE"); d != "" { // kept for read measurements
		mustOK(t, os.RemoveAll(d))
		mustOK(t, os.MkdirAll(filepath.Dir(d), 0o755))
		dir = d
	}''')
rep('''	s.optQ.Store(nil)
	res, err := s.Verify(true)''','''	if os.Getenv("DF138_QUIET") != "" { // three days without writes: every file ages, then passes run until nothing moves
		past := time.Now().Add(-72 * time.Hour)
		c0, w0 := df129CPU(), df129Wrote()
		s.sealSegments()
		filepath.Walk(dir, func(p string, fi os.FileInfo, err error) error {
			if err == nil && !fi.IsDir() {
				os.Chtimes(p, past, past)
			}
			return nil
		})
		var last int64
		for range 8 {
			r.passWith(ctx, true)
			a, _ := df129Alloc(dir)
			if a == last {
				break
			}
			last = a
		}
		syscall.Sync()
		b, _ := json.Marshal(map[string]any{"arm": df129Env("DF129_ARM", "base"), "scen": scen, "epoch": "quiet", "auth": last, "cpu": df129CPU() - c0, "wr": df129Wrote() - w0})
		fmt.Fprintln(out, string(b))
	}
	s.optQ.Store(nil)
	if d := os.Getenv("DF138_DUMP"); d != "" {
		df138Dump(t, s, d)
	}
	for _, lm := range func() (l []liveMan) {
		mustOK(t, s.eachLiveManifest(nil, func(lm liveMan) error { l = append(l, lm); return nil }))
		return
	}() { // every live version reads back exactly
		df129Read(t, s, lm)
	}
	res, err := s.Verify(true)''')
rep('''		w, err := dwDcoreOpenWRecord(bytes.NewReader(blob), int64(len(blob)))
''','''		if string(blob[:4]) == "ZH1\\x00" { // DF138: a joint block, already marked
			continue
		}
		w, err := dwDcoreOpenWRecord(bytes.NewReader(blob), int64(len(blob)))
''')
open(T+'/zeros3_df129lab_test.go','w').write(s)
