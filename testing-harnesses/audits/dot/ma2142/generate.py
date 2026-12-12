from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func agOpenGroup(');b=s.index('// apply makes',a);q=s[a:b]
old='b, err := io.ReadAll(io.NewSectionReader(f, 0, g.size))'
assert q.count(old)==1
q=q.replace(old,'''// A normal active group has a bounded snapshot size. Allocate exactly
    // once; keep the streaming-growth fallback for a larger group.
    var b []byte
    if g.size <= agTargetBytes {
        b = make([]byte, g.size)
        var n int
        n, err = f.ReadAt(b, 0)
        b = b[:n]
        // Match the section reader's treatment of a shorter snapshot.
        if err == io.EOF {
            err = nil
        }
    } else {
        b, err = io.ReadAll(io.NewSectionReader(f, 0, g.size))
    }''')
p.write_text(s[:a]+q+s[b:])
