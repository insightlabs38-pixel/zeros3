from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index("func walkFileBytes(")
b=s.index("\n}\n",a)+3
w=s[a:b]
old="""		info, err := d.Info()
		if err != nil {
			return err
		}"""
assert w.count(old)==1
w=w.replace(old,"""		info, err := d.Info()
		if err != nil {
			// A file listed earlier may be gone by the time its metadata is
			// read. Omit that entry, not the rest of the directory walk.
			if os.IsNotExist(err) {
				return nil
			}
			return err
		}""",1)
Path(sys.argv[2]).write_text(s[:a]+w+s[b:])
