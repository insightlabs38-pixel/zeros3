from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
mode=sys.argv[3]
a=s.index('func verifyPackFileReport(')
b=s.index('// verifyPackExact gates',a)
x=s[a:b]
def edit(old,new):
    global x
    assert x.count(old)==1,(old,x.count(old))
    x=x.replace(old,new,1)
if 'reader' in mode:
 edit('r := bufio.NewReaderSize(io.TeeReader(io.LimitReader(f, info.size-packFooterSize), body), 1<<20)','''bodyBytes:=info.size-packFooterSize
	r := bufio.NewReaderSize(io.TeeReader(io.LimitReader(f, bodyBytes), body), int(min(1<<20, bodyBytes)))''')
if 'borrow' in mode:
 edit('\tpayload := make([]byte, maxPackedChunkBytes)\n','')
 edit('''		buf := payload[:e.stored]
		if _, err := io.ReadFull(r, buf); err != nil {''','''		buf,err := previewPackPayload(r,int(e.stored))
		if err != nil {''')
 edit('''			continue
		}
		if accept''','''			_,_ = r.Discard(len(buf)) // Peek established that these bytes are buffered.
			continue
		}
		if accept''')
 edit('''		if accept != nil && !accept(e, logical, buf) {
			return info, nil, errPackNeedsRewrite
		}
	}''','''		// Raw logical output may itself alias buf. The callback consumes both
		// slices before the next reader operation can invalidate the view.
		if accept != nil && !accept(e, logical, buf) {
			return info, nil, errPackNeedsRewrite
		}
		_,_ = r.Discard(len(buf))
	}''')
 x+='''// previewPackPayload matches ReadFull's valid bytes/error distinction, but the
// returned bytes are only borrowed until the next Reader operation.
func previewPackPayload(r *bufio.Reader,n int)([]byte,error) {
	b,err:=r.Peek(n)
	if err==io.EOF && len(b)!=0 {err=io.ErrUnexpectedEOF}
	return b,err
}

'''
else:
 x+='''// Lab bridge: the original path keeps its separate payload scratch.
func previewPackPayload(r *bufio.Reader,n int)([]byte,error) {
	b:=make([]byte,n)
	k,e:=io.ReadFull(r,b)
	return b[:k],e
}

'''
if 'arena' in mode:
 edit('''		if e.codec != packCodecRaw && decoded == nil {
			decoded = make([]byte, maxPackedChunkBytes)
		}''','''		if n:=int(e.logical);e.codec!=packCodecRaw && len(decoded)<n{
			decoded=make([]byte,1<<bits.Len32(uint32(n-1)))
		}''')
if 'digest' in mode:
 edit('if hex.EncodeToString(body.Sum(nil)) != info.id {','''var sum [sha256.Size]byte
	var id [sha256.Size*2]byte
	hex.Encode(id[:],body.Sum(sum[:0]))
	if string(id[:]) != info.id {''')
s=s[:a]+x+s[b:]
Path(sys.argv[2]).write_text(s)
