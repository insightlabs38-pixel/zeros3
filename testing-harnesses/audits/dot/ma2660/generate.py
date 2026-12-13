from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
i=s.index('// syncFile is the complete M6A/M6B client pipeline')
j=s.index('// sameSyncLocalFile',i)
part=s[i:j]
old='chunks, total, serr := scanLocalFileForSync(cfg.LocalPath)'
assert part.count(old)==1
helper='''// scanObservedSyncSource binds the native point scan to the file observed
// before discovery and bounds the scan even if that file grows after open.
func scanObservedSyncSource(path string, before os.FileInfo) ([]syncLocalChunk, int64, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, 0, fmt.Errorf("%w: opening source: %v", errSyncLocalMutation, err)
	}
	defer f.Close()
	seen, err := f.Stat()
	if err != nil {
		return nil, 0, fmt.Errorf("%w: stat open source: %v", errSyncLocalMutation, err)
	}
	if !sameSyncLocalFile(before, seen) {
		return nil, 0, errSyncLocalMutation
	}
	return scanSyncReader(f, before.Size())
}

'''
Path(sys.argv[2]).write_text(s[:i]+helper+part.replace(old,'chunks, total, serr := scanObservedSyncSource(cfg.LocalPath, before)')+s[j:])
