from pathlib import Path
import sys
p,q=map(Path,sys.argv[1:])
s=p.read_text()
def repl(old,new):
    global s
    assert s.count(old)==1, (s.count(old),old[:90])
    s=s.replace(old,new,1)
repl('''	if len(body) > maxNativeBatchBytes {
		return output, errNativeBatchSize
	}
	resp, reply, err := cfg.signAndDoLimit(context.Background(), http.MethodPost, path, body,''','''	return nativeBatchCallBody[R](cfg, path, body)
}

func nativeBatchCallBody[R any](cfg syncClientConfig, path string, body []byte) (R, error) {
	var output R
	if len(body) > maxNativeBatchBytes {
		return output, errNativeBatchSize
	}
	resp, reply, err := cfg.signAndDoLimit(context.Background(), http.MethodPost, path, body,''')
repl('''	if reply.Version != nativeBatchVersion || len(reply.Items) != len(items) {
		return nil, errors.New("native batch reply does not match its request")
	}
	return reply.Items, nil
}

func wireAWSChunkSize''','''	return nativeBatchReplyItems(reply, len(items))
}

func nativeBatchReplyItems(reply nativeBatchEnvelope[nativeBatchItem], count int) ([]nativeBatchItem, error) {
	if reply.Version != nativeBatchVersion || len(reply.Items) != count {
		return nil, errors.New("native batch reply does not match its request")
	}
	return reply.Items, nil
}

func wireAWSChunkSize''')
repl('''	commits      []syncCommitRequest
	commitIndex  []int''','''	commits      []syncCommitRequest
	commitBody   []byte
	commitIndex  []int''')
repl('''	if len(control) > maxNativeBatchBytes {
		return errNativeBatchSize
	}
	w.missing = make(map[string]bool)''','''	if len(control) > maxNativeBatchBytes {
		return errNativeBatchSize
	}
	// At most two windows can overlap. Limit extra retained capacity to 1 MiB
	// per window; larger controls use the existing encode-on-send path.
	if len(w.commits) != 0 && cap(control) <= 1<<20 {
		w.commitBody = control
	}
	w.missing = make(map[string]bool)''')
repl('''		replies, err := nativeBatchItems(cfg.Dest, nativeBatchCommit, w.commits)
		if err != nil {
			return delivered, err
		}''','''		var replies []nativeBatchItem
		var err error
		if w.commitBody == nil {
			replies, err = nativeBatchItems(cfg.Dest, nativeBatchCommit, w.commits)
		} else {
			var reply nativeBatchEnvelope[nativeBatchItem]
			reply, err = nativeBatchCallBody[nativeBatchEnvelope[nativeBatchItem]](cfg.Dest, nativeBatchCommit, w.commitBody)
			w.commitBody = nil
			if err == nil {
				replies, err = nativeBatchReplyItems(reply, len(w.commits))
			}
		}
		if err != nil {
			return delivered, err
		}''')
q.write_text(s)
