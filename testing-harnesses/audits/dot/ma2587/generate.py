from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
key="func scanLocalFileForSync(path string) (chunks []syncLocalChunk, total int64, err error) {"
assert s.count(key)==1
s=s.replace(key,'''func scanLocalFileForSync(path string) ([]syncLocalChunk, int64, error) {
	return scanLocalFileForSyncSize(path, -1)
}

func scanLocalFileForSyncSize(path string, expected int64) ([]syncLocalChunk, int64, error) {''')
a=s.index("func scanLocalFileForSyncSize(");b=s.index("\n}\n",a)+3
x=s[a:b]
old='''	defer f.Close()
	c := newCDCChunker(f)'''
new='''	defer f.Close()
	return scanSyncReader(f, expected)
}

// A directory-window file's pre-scan size is its provisional charge.
// Discover any size drift before retaining its expanded plan. The
// extra byte distinguishes normal EOF from a growing source.
func scanSyncReader(r io.Reader, expected int64) (chunks []syncLocalChunk, total int64, err error) {
	if expected >= 0 && expected < math.MaxInt64 {
		r = io.LimitReader(r, expected+1)
	}
	c := newCDCChunker(r)'''
assert x.count(old)==1
x=x.replace(old,new)
old="\t\tsum := sha256.Sum256(chunk)"
assert x.count(old)==1
x=x.replace(old,'''		if expected >= 0 && int64(len(chunk)) > expected-offset {
			return nil, 0, fmt.Errorf("%w: local file grew during scan", errSyncLocalMutation)
		}
'''+old)
old="\treturn chunks, offset, nil"
assert x.count(old)==1
x=x.replace(old,'''	if expected >= 0 && offset != expected {
		return nil, 0, fmt.Errorf("%w: local file shrank during scan", errSyncLocalMutation)
	}
'''+old)
s=s[:a]+x+s[b:]
old="scanLocalFileForSync(job.cfg.LocalPath)"
assert s.count(old)==1
s=s.replace(old,"scanLocalFileForSyncSize(job.cfg.LocalPath, job.before.Size())")
Path(sys.argv[2]).write_text(s)
