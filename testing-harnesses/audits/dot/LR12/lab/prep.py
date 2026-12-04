from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='case nativeBatchNegotiate:\n\t\titems, err := decodeNativeBatch[syncChunkDescriptor](body, maxSyncBatchDescriptors)'
b='''case nativeBatchNegotiate:
		if bytes.HasPrefix(body, []byte("ZR12")) {
			srv.lr12Negotiate(w, r, body)
			return
		}
		items, err := decodeNativeBatch[syncChunkDescriptor](body, maxSyncBatchDescriptors)'''
assert s.count(a)==1
s=s.replace(a,b)
a='nativeStreams    nativeStreamFlights'
assert s.count(a)==1
s=s.replace(a,a+'\n\tlr12Basis        *lr12Index // scratch-fixture basis; immutable after server construction')
Path(sys.argv[2]).write_text(s)
