from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:])
s=a.read_text()
i=s.index('func (b *authRepBody) readSeek(')
j=s.index('func (b *authRepBody) ReadAt',i)
p=s[i:j]
mark='\tcase repKindParquet, repKindSST, repKindSplice, repKindBitPatch, repKindDeflateTranslate, repKindZip, repKindExe:'
assert p.count(mark)==1
p=p.replace(mark,'''	case repKindConcat:
		// Reuse the flat stored extent path, not the optional tree dispatcher.
		if !concatRangeSupported(call.Rep, off, off+want) {
			return 0, false, nil
		}
		if err := concatReadRange(call, off, want, repAppendWriter{&buf}); err != nil {
			return 0, true, err
		}
	case repKindCAR, repKindParquet, repKindSST, repKindSplice, repKindBitPatch, repKindDeflateTranslate, repKindZip, repKindExe:''')
b.write_text(s[:i]+p+s[j:])
