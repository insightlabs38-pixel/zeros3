from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
key="// runDirSyncWindow transfers, checks and commits"
assert s.count(key)==1
s=s.replace(key,'''// dirSyncInput owns the one open source descriptor used by a transfer
// worker. Its path is meaningful only while the descriptor is open.
type dirSyncInput struct {
	file *os.File
	path string
}

func (in *dirSyncInput) close() {
	if in.file != nil {
		in.file.Close()
	}
	in.file, in.path = nil, ""
}

func (in *dirSyncInput) forPath(path string) (*os.File, error) {
	if in.file != nil && in.path == path {
		return in.file, nil
	}
	in.close()
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	in.file, in.path = f, path
	return f, nil
}

'''+key)
a=s.index("func runDirSyncWindow(");b=s.index("\n}\n",a)+3
body=s[a:b]
i=body.index("\t\t\tvar open *os.File")
j=body.index("\t\t\t\toffset := job.plan.offsetBySHA",i)
body=body[:i]+'''			var input dirSyncInput
			defer input.close()
			read := func(job *dirSyncJob, d syncChunkDescriptor, sum [32]byte, dst []byte) error {
				open, err := input.forPath(job.cfg.LocalPath)
				if err != nil {
					return fmt.Errorf("%w: re-reading chunks for upload: %v", errSyncLocalMutation, err)
				}
'''+body[j:]
Path(sys.argv[2]).write_text(s[:a]+body+s[b:])
