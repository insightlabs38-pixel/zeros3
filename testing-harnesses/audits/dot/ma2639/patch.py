from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
def one(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
a=s.index('func nativeBatchCall[')
b=s.index('func wireAWSChunkSize',a)
m=s[a:b]
key='''	if len(body) > maxNativeBatchBytes {'''
assert m.count(key)==1
m=m.replace(key,'''	return nativeBatchCallBody[R](cfg, path, body)
}

func nativeBatchCallBody[R any](cfg syncClientConfig, path string, body []byte) (R, error) {
	var output R
'''+key)
key='''	if err != nil {
		return nil, err
	}
	if reply.Version != nativeBatchVersion || len(reply.Items) != len(items) {'''
assert m.count(key)==1
m=m.replace(key,'''	if err != nil {
		return nil, err
	}
	return nativeBatchValidateItems(reply, len(items))
}

func nativeBatchValidateItems(reply nativeBatchEnvelope[nativeBatchItem], count int) ([]nativeBatchItem, error) {
	if reply.Version != nativeBatchVersion || len(reply.Items) != count {''')
s=s[:a]+m+s[b:]
one('type nativeReplWindow struct {','''type nativeReplWindow struct {
	commitBody []byte''')
a=s.index('func planNativeReplWindow(')
b=s.index('func runNativeReplWindow(',a)
m=s[a:b]
key='''	w.missing = make(map[string]bool)'''
assert m.count(key)==1
m=m.replace(key,'''	// Keep only a small immutable envelope through transfer. The
	// large-window path still does not hold a rendered body.
	if cap(control) <= 256 << 10 {
		w.commitBody = control
	}
'''+key)
s=s[:a]+m+s[b:]
one('''		replies, err := nativeBatchItems(cfg.Dest, nativeBatchCommit, w.commits)
		if err != nil {
			return delivered, err
		}''','''		var replies []nativeBatchItem
		var err error
		if w.commitBody != nil {
			answer, callErr := nativeBatchCallBody[nativeBatchEnvelope[nativeBatchItem]](cfg.Dest, nativeBatchCommit, w.commitBody)
			w.commitBody = nil
			err = callErr
			if err == nil {
				replies, err = nativeBatchValidateItems(answer, len(w.commits))
			}
		} else {
			replies, err = nativeBatchItems(cfg.Dest, nativeBatchCommit, w.commits)
		}
		if err != nil {
			return delivered, err
		}''')
if len(sys.argv)>3 and sys.argv[3]=='probe':
 one('type nativeReplWindow struct {','var ma2639CaptureCap int\n\ntype nativeReplWindow struct {')
 one('if cap(control) <= 256 << 10 {','if cap(control) <= ma2639CaptureCap {')
Path(sys.argv[2]).write_text(s)
