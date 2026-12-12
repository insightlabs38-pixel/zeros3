from pathlib import Path
import sys
p=Path(sys.argv[1]);s=p.read_text()
a=s.index('func xdFramePayload(');b=s.index('// xdLZRCRecode',a);r=s[a:b]
q='''		for _, k := range try {
			z := xdDeflateDict(progs[k].prog, dict)'''
assert r.count(q)==1
r=r.replace(q,'''		// Writer.Reset reinstalls the original dictionary. Reuse the encoder
		// only within this candidate, with independent output for each trial.
		var writer *flate.Writer
		for _, k := range try {
			var z []byte
			if len(try) == 1 {
				z = xdDeflateDict(progs[k].prog, dict)
			} else {
				var out bytes.Buffer
				if writer == nil {
					writer, _ = flate.NewWriterDict(&out, 6, dict)
				} else {
					writer.Reset(&out)
				}
				_, _ = writer.Write(progs[k].prog)
				_ = writer.Close()
				z = out.Bytes()
			}''')
p.write_text(s[:a]+r+s[b:])
