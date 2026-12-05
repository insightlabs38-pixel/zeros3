from pathlib import Path
import sys
base=Path(sys.argv[1]).read_text()
mode=sys.argv[2]
out=Path(sys.argv[3])
start=base.index("\tents, err := os.ReadDir(c.dir)\n",base.index("func (c *rgPlanCache) scan()"))
end=base.index("\tslices.SortFunc(c.old",start)
s="""	dir, err := os.Open(c.dir)
	if err != nil {
		return
	}
	var stale []string
	collect := func(info fs.FileInfo) {
		if !info.Mode().IsRegular() {
			return
		}
		name := info.Name()
		if strings.HasPrefix(name, "tmp-") {
			if time.Since(info.ModTime()) > time.Hour {
				stale = append(stale, name)
			}
			return
		}
		n := info.Size()
		if st, ok := info.Sys().(*syscall.Stat_t); ok {
			n = max(n, st.Blocks*512)
		}
		c.old = append(c.old, rgPlanEnt{name, n, info.ModTime()})
		c.total += n
	}
"""
if mode=="bulk":
    s+="""	infos, err := dir.Readdir(-1)
	if err == nil {
		for _, info := range infos {
			collect(info)
		}
	}
"""
else:
    assert mode=="batch"
    s+="""	for {
		var infos []fs.FileInfo
		infos, err = dir.Readdir(128)
		for _, info := range infos {
			collect(info)
		}
		if err != nil {
			if err == io.EOF {
				err = nil
			}
			break
		}
	}
"""
s+="""	dir.Close()
	if err != nil {
		// ReadDir can skip a metadata error on a single entry. Preserve
		// the original successful-entry behavior on unusual I/O errors.
		c.total, c.old, stale = 0, nil, nil
		ents, err := os.ReadDir(c.dir)
		if err != nil {
			return
		}
		for _, e := range ents {
			if info, err := e.Info(); err == nil {
				collect(info)
			}
		}
	}
	for _, name := range stale {
		os.Remove(filepath.Join(c.dir, name))
	}
"""
out.write_text(base[:start]+s+base[end:])
