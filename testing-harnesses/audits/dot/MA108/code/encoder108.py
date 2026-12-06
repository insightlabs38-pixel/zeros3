from pathlib import Path
import sys
src,dst=sys.argv[1:]
s=Path(src).read_text()
a=s.index('func repDXwalkSourceVisit(');z=s.index('\n// Port source',a)
f=s[a:z]
sig='func repDXwalkSourceVisit(f *repDXFile, source *repDXwalkSource, o repDXWalkOpts, visit func(repDXSlot) error, metadata bool) (*repDXWalked, error) {'
assert f.startswith(sig)
f=f.replace(sig,sig+'''
	return repDXwalkSourceVisitReserved(f, source, o, visit, metadata, false)
}

func repDXwalkSourceVisitReserved(f *repDXFile, source *repDXwalkSource, o repDXWalkOpts, visit func(repDXSlot) error, metadata, reserveItems bool) (*repDXWalked, error) {''',1)
assert f.count('if metadata {')==1
f=f.replace('if metadata {','if metadata && reserveItems {',1)
s=s[:a]+f+s[z:]
a=s.index('func repDXEncodeAt(');z=s.index('\n// Port source',a)
f=s[a:z]
old='w, err := repDXWalkAtVisit(f, r, repDXWalkOpts{Offsets: true, Debug: true}, func(repDXSlot) error {'
assert f.count(old)==1
f=f.replace(old,'''w, err := repDXwalkSourceVisitReserved(f, &repDXwalkSource{r:r,size:f.Size,lo:-1}, repDXWalkOpts{Offsets: true, Debug: true}, func(repDXSlot) error {''',1)
old='''		return nil
	})
	if err != nil {
		return nil, err
	}
	if cfg.Observe != nil {
		cfg.Observe("walk")
	}'''
assert f.count(old)==1
f=f.replace(old,old.replace('\n\t})','\n\t},true,true)',1))
Path(dst).write_text(s[:a]+f+s[z:])
