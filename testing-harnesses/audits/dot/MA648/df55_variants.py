from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
assert sys.argv[2] in ('stat', 'names')
a=s.index('func openRemoteDiskCache')
b=s.index('func (c *remoteDiskCache) bytes()',a)
start=s[a:b]
assert start.count('allocatedBytes(filepath.Join(dir, e.Name()))')==1
if sys.argv[2]=='stat':
    helper="""func startupRemoteAllocatedBytes(path string) int64 {
        var st syscall.Stat_t
        for {
            err := syscall.Stat(path, &st)
            if err == syscall.EINTR { continue }
            if err != nil { return 0 }
            return st.Blocks * 512
        }
    }

"""
    s=s[:a]+helper+start.replace('allocatedBytes(filepath.Join(dir, e.Name()))','startupRemoteAllocatedBytes(filepath.Join(dir, e.Name()))')+s[b:]
else:
    before="""\tents, _ := os.ReadDir(dir)
\tenum := time.Since(begin)
\tbegin = time.Now()
\tfor _, e := range ents {
\t\tif !strings.HasSuffix(e.Name(), ".rpc") {
\t\t\tos.Remove(filepath.Join(dir, e.Name()))
\t\t\tcontinue
\t\t}
\t\tc.used += allocatedBytes(filepath.Join(dir, e.Name()))
\t}
\tif receiveStartup648 != nil { receiveStartup648(enum,time.Since(begin),len(ents)) }"""
    after="""\tvar enum, account time.Duration
\tvar count int
\tif f, err := os.Open(dir); err == nil {
\t\tfor {
\t\t\tnames, err := f.Readdirnames(256)
\t\t\tenum += time.Since(begin)
\t\t\tbegin = time.Now()
\t\t\tcount += len(names)
\t\t\tfor _, name := range names {
\t\t\t\tif !strings.HasSuffix(name, ".rpc") {
\t\t\t\t\tos.Remove(filepath.Join(dir, name))
\t\t\t\t\tcontinue
\t\t\t\t}
\t\t\t\tc.used += allocatedBytes(filepath.Join(dir, name))
\t\t\t}
\t\t\taccount += time.Since(begin)
\t\t\tbegin = time.Now()
\t\t\tif err != nil || len(names) == 0 { break }
\t\t}
\t\tf.Close()
\t}
\tif receiveStartup648 != nil { receiveStartup648(enum,account,count) }"""
    assert start.count(before)==1
    s=s[:a]+start.replace(before,after)+s[b:]
Path(sys.argv[3]).write_text(s)
