from pathlib import Path
import sys
src,dst=map(Path,sys.argv[1:])
s=src.read_text()
needle="func (s *Store) requireUpload(bucket, key, uploadID string) error {\n\ts.mu.Lock()\n\tdefer s.mu.Unlock()"
assert s.count(needle)==1
s=s.replace(needle, """func (s *Store) requireUpload(bucket, key, uploadID string) error {
    started := time.Now()
    s.mu.Lock()
    acquired := time.Now()
    defer func(){
        held := time.Since(acquired)
        s.mu.Unlock()
        if socket:=ma3287Socket.Load(); socket!=nil{
            (*socket)(s,"preflight",acquired.Sub(started),held)
        }
    }()""")
dst.write_text(s)
