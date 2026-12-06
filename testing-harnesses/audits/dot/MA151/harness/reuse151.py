#!/usr/bin/env python3
"""Generate independent per-command workspace arms without altering the durable gate."""
from pathlib import Path
import sys
src,dst,mode=Path(sys.argv[1]),Path(sys.argv[2]),sys.argv[3]
assert mode in ("verify","proof","copy","all")
s=src.read_text()
if mode in ("verify","proof","all"):
    begin=s.index("func verifyPackFileGate(")
    end=s.index("// previewPackPayload",begin)
    f=s[begin:end]
    d=f[:f.index(" (packInfo, []packEntry, error)")+len(" (packInfo, []packEntry, error)")]
    assert d.startswith("func verifyPackFileGate(")
    assert f.count("var decoded []byte")==1
    old="r := bufio.NewReaderSize(io.TeeReader(io.LimitReader(f, bodyBytes), body), int(min(1<<20, bodyBytes)))"
    assert f.count(old)==1
    f=f.replace(old,'''var r *bufio.Reader
	reader := io.TeeReader(io.LimitReader(f, bodyBytes), body)
	width := int(min(1<<20, bodyBytes))
	if ws == nil {
		r = bufio.NewReaderSize(reader, width)
	} else {
		if ws.reader == nil || ws.reader.Size() < width {
			ws.reader = bufio.NewReaderSize(reader, width)
		} else {
			ws.reader.Reset(reader)
		}
		r = ws.reader
		defer r.Reset(nil)
	}''')
    f=f.replace("var decoded []byte","var decoded []byte\n\tif ws != nil { decoded = ws.decoded }")
    old="decoded = make([]byte, 1<<bits.Len32(uint32(n-1)))"
    assert f.count(old)==1
    f=f.replace(old,old+"\n\t\t\tif ws != nil { ws.decoded = decoded }")
    if mode in ('proof','all'):
        old='''		if n := int(e.logical); e.codec != packCodecRaw && len(decoded) < n {'''
        assert f.count(old)==1
        f=f.replace(old,'''		// Only the recall-owned path may discard a block at a time.
		// Retrying a failed bounded proof through the ordinary decoder
		// restores the original diagnostics and error handling.
		if ws != nil && accept == nil && damaged == nil && e.codec == packCodecBlocked &&
			e.logical > 128<<10 && proveBlockedPayload147(buf, e.logical, e.sha, &ws.proof, dicts) == nil {
			_, _ = r.Discard(len(buf))
			continue
		}
'''+old)
    payload="""type packVerifyWorkspace151 struct {
	reader *bufio.Reader
	decoded, proof []byte
}

"""+d+""" {
	return verifyPackFileGate151(path, gate, accept, damaged, nil)
}

"""
    f=f.replace(d,d.replace("func verifyPackFileGate(", "func verifyPackFileGate151(").replace(") (packInfo, []packEntry, error)",", ws *packVerifyWorkspace151) (packInfo, []packEntry, error)"),1)
    s=s[:begin]+payload+f+s[end:]
    begin=s.index("func (s *Store) remoteRecall(")
    end=s.index("// RemoteCollectReport",begin)
    f=s[begin:end]
    f=f.replace("rep := RemoteRecallReport{DryRun: !apply}","rep := RemoteRecallReport{DryRun: !apply}\n\tvar verifyWS packVerifyWorkspace151",1)
    assert f.count("verifyPackFile(out.Name())")==1
    f=f.replace("verifyPackFile(out.Name())","verifyPackFileGate151(out.Name(), nil, nil, nil, &verifyWS)")
    s=s[:begin]+f+s[end:]
if mode in ('copy','all'):
    begin=s.index("func (s *Store) remoteRecall(")
    end=s.index("// RemoteCollectReport",begin)
    f=s[begin:end]
    f=f.replace("rep := RemoteRecallReport{DryRun: !apply}","rep := RemoteRecallReport{DryRun: !apply}\n\tvar copyBuf []byte",1)
    assert f.count("_, err = io.Copy(out, in)")==1
    f=f.replace("_, err = io.Copy(out, in)",'''if copyBuf == nil { copyBuf = make([]byte, 32<<10) }
			// Keep the pack overlay and the ordinary 32 KiB transfer
			// geometry; the wrappers let the caller own that scratch.
			_, err = io.CopyBuffer(struct{ io.Writer }{out}, struct{ io.Reader }{in}, copyBuf)''')
    s=s[:begin]+f+s[end:]
dst.write_text(s)
