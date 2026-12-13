from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
raw=Path(sys.argv[3]).read_text()
p=raw[raw.index('// Experiment,'):]
p=p.replace('func ma2653FittingPrefix','func nativeRenderedCommitPrefix').replace('// Experiment, with a narrow precondition:', '// Local-only precondition:')
at=s.index('func planNativeReplWindow(')
s=s[:at]+p+'\n\n'+s[at:]
left=s.index('func planNativeReplWindow(');right=s.index('// runNativeReplWindow',left)
m=s[left:right]
old='''	if len(control) > maxNativeBatchBytes {
		return errNativeBatchSize
	}'''
assert m.count(old)==1
m=m.replace(old,'''	if len(control) > maxNativeBatchBytes {
		n:=nativeRenderedCommitPrefix(control,maxNativeBatchBytes)
		if n>0 && n<len(w.commits) {return &nativeDescribeBatchSizeError{prefix:n}}
		return errNativeBatchSize
	}''')
Path(sys.argv[2]).write_text(s[:left]+m+s[right:])
