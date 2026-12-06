from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('\tcase b.coder == packCoderLZRC && len(dict.data) == 0:')
b=s.index('\tcase b.coder == packCoderLZRC && dict.wins',a)
s=s[:a]+s[b:]
def change(a,b):
    global s
    if s.count(a)!=1:raise ValueError(a)
    s=s.replace(a,b,1)
change('b.coder == packCoderLZRC && dict.wins != nil && len(dst) <= 1<<nativeBlockLog:', 'b.coder == packCoderLZRC && len(dict.data) != 0 && dict.wins != nil && len(dst) <= 1<<nativeBlockLog:')
change('''		if len(win) != len(dict.data)+len(dst) {
			win = make([]byte, len(dict.data)+len(dst))
		}
		copy(win, dict.data)
''','''		prefix := len(dict.data)
		if prefix == 0 {
			win = dst // without a dictionary, dst is the complete history window
		} else {
			if len(win) != prefix+len(dst) {
				win = make([]byte, prefix+len(dst))
			}
			copy(win, dict.data)
		}
''')
a=s.index('\t\tprefix := len(dict.data)')
b=s.index('\n\tdefault:',a)
alt=s[a:b].replace('lzrcDecode(win, len(dict.data), p, &m)','lzrcDecode(win, prefix, p, &m)').replace('\t\tcopy(dst, win[len(dict.data):])','\t\tif prefix != 0 {\n\t\t\tcopy(dst, win[prefix:])\n\t\t}')
s=s[:a]+alt+s[b:]
Path(sys.argv[2]).write_text(s)
