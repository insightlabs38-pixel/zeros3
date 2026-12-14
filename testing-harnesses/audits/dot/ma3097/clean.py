from pathlib import Path
import hashlib,sys
raw=Path(sys.argv[1]).read_bytes()
assert hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()=="5b26f4bbe9120694084db55cb7cb761681b8af66"
s=raw.decode()
a='''func (s *Store) commitTxn(recs []segRecord, frames []byte, off int64, first uint64, n int, tail []byte) (func(bool), error) {
	data := encodeTxnUnit'''
b='''func (s *Store) commitTxn(recs []segRecord, frames []byte, off int64, first uint64, n int, tail []byte) (func(bool), error) {
    // Prove the envelope fits before creating a segment request. This
    // rejection cannot leave a durable unit at the journal offset.
    if len(frames) > maxPackedChunkBytes-txnFixedBytes-len(tail) {
        return nil,&segWriteUndone{err:errors.New("publication unit exceeds the segment record limit")}
    }
	data := encodeTxnUnit'''
assert s.count(a)==1
Path(sys.argv[2]).write_text(s.replace(a,b))
