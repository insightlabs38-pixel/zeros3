from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func walkFileBytes(")
b=s.index("\n}\n",a)+3
p=s[a:b]
old="""		info, err := d.Info()
		if err != nil {
			return err
		}"""
assert p.count(old)==1
p=p.replace(old,"""		if ma2970BeforeInfo != nil {ma2970BeforeInfo(path)}
		info, err := d.Info()
		if err != nil {
			if ma2970Continue.Load() && os.IsNotExist(err) {
				return nil
			}
			return err
		}""",1)
Path(sys.argv[2]).write_text(s[:a]+"""var ma2970BeforeInfo func(string)
var ma2970Continue atomic.Bool

"""+p+s[b:])
