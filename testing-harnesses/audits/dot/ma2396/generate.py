from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
i=s.index('func (w *rgBlob) Write')
j=s.index('func (w *rgBlob) align',i)
old=s[i:j]
new='''var ma2396WriteMode byte

func (w *rgBlob) Write(p []byte) (int, error) {
    n := len(p)
    if ma2396WriteMode == 2 {
        w.b = append(w.b, p...)
        end := len(w.b)
        for w.start <= end-xdPieceSize {
            w.start += xdPieceSize
            w.ends = append(w.ends, w.start)
        }
        return n, nil
    }
'''
prefix=old.index('\n')
new+=old[prefix+1:].replace('return len(p), nil','''if ma2396WriteMode == 1 { return n, nil }
    return len(p), nil''')
p.write_text(s[:i]+new+s[j:])
