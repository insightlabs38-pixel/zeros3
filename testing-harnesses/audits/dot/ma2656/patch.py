from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
helper=Path(sys.argv[3]).read_text()
helper=helper[helper.index('func ma2655TextBound('):helper.index('func ma2655Encode(')]
helper=helper.replace('ma2655TextBound','nativeCommitTextBound').replace('ma2655CommitBound','nativeValidatedCommitBound')
probe=len(sys.argv)>4 and sys.argv[4]=='probe'
if probe:
 helper+='var ma2656EnableBound bool\nvar ma2656UsedBound int\n\n'
i=s.index('func planNativeReplWindow(')
s=s[:i]+helper+s[i:]
a=s.index('func planNativeReplWindow(');b=s.index('// runNativeReplWindow',a)
m=s[a:b]
old='''	control, err := json.Marshal(nativeBatchEnvelope[syncCommitRequest]{Version: nativeBatchVersion, Items: w.commits})
	if err != nil {
		return err
	}
	if len(control) > maxNativeBatchBytes {
		return errNativeBatchSize
	}'''
assert m.count(old)==1
ok='nativeValidatedCommitBound(w.commits) <= maxNativeBatchBytes'
if probe:ok='ma2656EnableBound && '+ok
new='	if '+ok+' {\n'
if probe:new+='		ma2656UsedBound++\n'
new+='		// Already validated, canonical chunk descriptors have a safe bound.\n	} else {\n'+''.join('\t'+line+'\n' for line in old.splitlines())+'	}'
m=m.replace(old,new)
Path(sys.argv[2]).write_text(s[:a]+m+s[b:])
