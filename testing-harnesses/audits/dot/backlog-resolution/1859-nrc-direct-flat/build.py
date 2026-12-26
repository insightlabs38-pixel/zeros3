from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a=s.index('func ncNumcoreNRCDecode('); b=s.index('\n}',a)+2
old=s[a:b]
before='''\t\tt, err := ncNumcore_newTab(f)
\t\tif err != nil {
\t\t\treturn nil, err
\t\t}
\t\tfor slot := 0; slot < ncNumcore_ransM; slot++ {
\t\t\tsy := uint32(t.dec[slot])
\t\t\tflat[i][slot] = uint32(t.freq[sy])<<19 | (uint32(slot)-uint32(t.start[sy]))<<7 | sy
\t\t}'''
after='''        // Directly expand the checked frequencies into the final flat table.
        // The stock empty context has symbol zero, zero frequency and slot bias.
        slot := 0
        for sym, freq := range f {
            if int(freq) > ncNumcore_ransM-slot {
                return nil, ncNumcoreErrCorrupt
            }
            entry := uint32(freq)<<19 | uint32(sym)
            for j := 0; j < int(freq); j++ {
                flat[i][slot+j] = entry | uint32(j)<<7
            }
            slot += int(freq)
        }
        if slot == 0 {
            for j := range flat[i] {
                flat[i][j] = uint32(j)<<7
            }
        } else if slot != ncNumcore_ransM {
            return nil, ncNumcoreErrCorrupt
        }'''
assert old.count(before)==1
new=old.replace(before,after)
Path(sys.argv[2]).write_text(s[:a]+new+s[b:])
Path(sys.argv[3]).write_text('package main\nimport "encoding/binary"\n'+old.replace('func ncNumcoreNRCDecode(', 'func stockNRCDecode1859('))
