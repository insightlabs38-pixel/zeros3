"""Derived metadata control: validate first, then walk without layouts or maps."""
from pathlib import Path
from sys import argv
p=Path(argv[1])
s=p.read_text()
a=s.index("type repSSMetaPiece ")
b=s.index("func repSSWalkBlockMode",a)
s=s[:a]+"""// The optional visitor receives keys only when the caller needs them.
"""+s[b:]
s=s.replace("piece func(repSSMetaPiece)", "visit func(key, val []byte, restart bool) error",1)
s=s.replace("if fn != nil {\n\t\t\tkey", "if fn != nil || visit != nil {\n\t\t\tkey",1)
a=s.index("\t\t\tif err := fn(l.Entries, key, b[keyEnd:valueEnd]);")
b=s.index("\t\tl.Entries++",a)
s=s[:a]+"""            if fn != nil {
                if err := fn(l.Entries, key, b[keyEnd:valueEnd]); err != nil { return nil, err }
            } else if err := visit(key, b[keyEnd:valueEnd], isRestart); err != nil {
                return nil, err
            }
        }
"""+s[b:]
a=s.index("\t// Retain validated offsets only;")
b=s.index("\n}\n",a)
s=s[:a]+"""    // Validate the whole block before observing a prefix. The second walk
    // consumes the restart bits directly and retains neither layout nor offsets.
    if _, err := repSSWalkBlockMode(dec, lim, nil, nil, false); err != nil { return err }
    _, err = repSSWalkBlockMode(dec, lim, nil, fn, false)
    return err"""+s[b:]
Path(argv[2]).write_text(s)
