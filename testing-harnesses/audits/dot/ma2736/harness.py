from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='sources, records = 96, 24\n\t\tcfg.Compress = true'
assert s.count(a)==1
s=s.replace(a,'''sources, records = 96, 24
		if os.Getenv("MA2736_WIDE") == "1" {
			sources, records = 48, 144
		}
		cfg.Compress = true''')
a='n += 3177'
assert s.count(a)==1
s=s.replace(a,'''if os.Getenv("MA2736_WIDE") == "1" {
				n += 720
			} else {
				n += 3177
			}''')
Path(sys.argv[2]).write_text(s)
