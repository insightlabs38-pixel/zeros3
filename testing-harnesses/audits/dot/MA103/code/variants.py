from pathlib import Path
import sys
src,dst,*m=sys.argv[1:]
s=Path(src).read_text()
i=s.index('func repDXEncodeAt('); j=s.index('\n// Port source:',i)
x=s[i:j]
def r(a,b):
 global x
 assert x.count(a)==1,(a[:60],x.count(a))
 x=x.replace(a,b)
r('''	slotCount := 0
	w, err := repDXWalkAtVisit(f, r, repDXWalkOpts{Offsets: true, Debug: true}, func(repDXSlot) error {''','''	slotCount := 0
	at, materialized := r.(*bytes.Reader)
	materialized = materialized && at != nil && at.Size() == f.Size
	var patches []repIXPatch
	/*reserve*/
	w, err := repDXWalkAtVisit(f, r, repDXWalkOpts{Offsets: true, Debug: true}, func(slot repDXSlot) error {''')
r('''			return fmt.Errorf("%w: patch count", repDXErrLimit)
		}
		return nil''','''			return fmt.Errorf("%w: patch count", repDXErrLimit)
		}
		if materialized {
			var b [5]byte
			lo := slot
			lo.Off = 0
			repDXMaskSlot(b[:slot.Len], &lo)
			patches = append(patches, repIXPatch{Off: slot.Off, Len: slot.Len, Bytes: b})
		}
		return nil''')
r('''	patches := make([]repIXPatch, slotCount)
	patchIndex := 0''','''	// Generic ReaderAt keeps its separate checked pass, including late errors.
	if !materialized {
	patches = make([]repIXPatch, slotCount)
	patchIndex := 0''')
r('''	if patchIndex != len(patches) {
		return nil, repDXbad("source changed during analysis")
	}
	masked, err''','''	if patchIndex != len(patches) {
		return nil, repDXbad("source changed during analysis")
	}
	}
	masked, err''')
if "reserve" in m:
 r("/*reserve*/","if materialized { patches=make([]repIXPatch,0,min(int(f.Size/8),1<<20)) }")
else:
 r("/*reserve*/","")
Path(dst).write_text(s[:i]+x+s[j:])
