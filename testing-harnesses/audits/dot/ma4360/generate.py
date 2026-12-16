from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:]);s=p.read_text()
i=s.index('func planNativeReplWindow(');j=s.index('// runNativeReplWindow',i);f=s[i:j]
x='''	control, err := json.Marshal(nativeBatchEnvelope[syncCommitRequest]{Version: nativeBatchVersion, Items: w.commits})
	if err != nil {
		return err
	}
	if len(control) > maxNativeBatchBytes {
		return errNativeBatchSize
	}'''
assert f.count(x)==1
f=f.replace(x,'''	size, err := nativeCommitEnvelopeSize(w.commits)
	if err != nil {
		return err
	}
	if size > maxNativeBatchBytes {
		return errNativeBatchSize
	}''')
f+='''// nativeCommitCount counts the transient Encoder output without
// copying its scratch into a new body. The actual sender still
// serializes and signs its original envelope exactly as before.
type nativeCommitCount int

func (c *nativeCommitCount) Write(p []byte) (int, error) {
	*c += nativeCommitCount(len(p))
	return len(p), nil
}

func nativeCommitEnvelopeSize(commits []syncCommitRequest) (int, error) {
	var n nativeCommitCount
	enc := json.NewEncoder(&n)
	if err := enc.Encode(nativeBatchEnvelope[syncCommitRequest]{Version: nativeBatchVersion, Items: commits}); err != nil {
		return 0, err
	}
	return int(n) - 1, nil // Encoder adds one trailing newline; Marshal does not.
}

'''
q.write_text(s[:i]+f+s[j:])
