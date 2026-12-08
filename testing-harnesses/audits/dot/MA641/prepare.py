from pathlib import Path
from sys import argv
s=Path(argv[1]).read_text().replace('"strings"\n','"strings"\n	"syscall"\n')
at=s.index('func TestF12RemoteDiskCacheHandleBound')
s=s[:at]+'''// f12CachePhysicalBytes independently walks the directory. File length is not
// a valid physical receipt when the final bytes occupy another FS block.
func f12CachePhysicalBytes(t *testing.T, dir string, wantFiles int) int64 {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != wantFiles {
		t.Fatalf("physical cache contains %d files, want %d", len(entries), wantFiles)
	}
	var total int64
	for _, e := range entries {
		fi, err := os.Lstat(filepath.Join(dir, e.Name()))
		if err != nil {
			t.Fatal(err)
		}
		st, ok := fi.Sys().(*syscall.Stat_t)
		if !ok || !fi.Mode().IsRegular() || !strings.HasSuffix(e.Name(), ".rpc") || st.Blocks <= 0 {
			t.Fatalf("unexpected physical cache entry %q", e.Name())
		}
		total += st.Blocks * 512
	}
	return total
}

'''+s[at:]
assert s.count('int64(objects) * c.slot()')==1 and s.count('int64(objects/2) * c.slot()')==1
s=s.replace('int64(objects) * c.slot()', 'f12CachePhysicalBytes(t, dir, objects)').replace('int64(objects/2) * c.slot()', 'f12CachePhysicalBytes(t, dir, objects/2)')
Path(argv[2]).write_text(s)
