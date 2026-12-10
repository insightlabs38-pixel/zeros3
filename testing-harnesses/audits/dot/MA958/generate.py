from pathlib import Path
p=Path(__file__).resolve().parent
s=(p.parent/'ma879/pristine/zeros3.go').read_text()
orig=(p.parent/'ma954/src/ma954_test.go').read_text()
q=orig.replace('MA954','MA958').replace('ma954','ma958')
a=s.index('func (z *zipAhead) ReadAt');b=s.index('// 16e4. Grouped authority',a);r=s[a:b]
def edit(a,b):
 global r
 assert r.count(a)==1,a
 r=r.replace(a,b)
edit('''	if off < 0 || off+int64(len(p)) > z.size {
		return 0, repCorrupt("zip plaintext read %d+%d of %d", off, len(p), z.size)
	}''','''	window, err := z.window(off, int64(len(p)))
	if err != nil { return 0,err }
	return copy(p,window),nil
}

// window borrows bytes while the caller holds mu.
func (z *zipAhead) window(off, want int64) ([]byte,error) {
	if off < 0 || off+want > z.size {
		return nil, repCorrupt("zip plaintext read %d+%d of %d", off, want, z.size)
	}''')
edit('off+int64(len(p)) > z.lo+int64(len(z.buf))','off+want > z.lo+int64(len(z.buf))')
edit('max(int64(len(p)), zipAheadBytes)','max(want, zipAheadBytes)')
edit('return 0, fmt.Errorf("%w: zip plaintext short at %d: %v", errRepShort, off, err)','return nil, fmt.Errorf("%w: zip plaintext short at %d: %v", errRepShort, off, err)')
edit('return copy(p, z.buf[off-z.lo:]), nil','return z.buf[off-z.lo:off-z.lo+want],nil')
edit('var plain io.ReaderAt = body','base:=&ma958Reads{r:body,calls:&ma958BodyCalls,ask:&ma958BodyBytes}\n var plain io.ReaderAt = base')
edit('plain = &zipAhead{ra: body, size: last.plain + last.plainLen} // never past what the range replays','''limit:=last.plain+last.plainLen
  if last.kind==zipSegStored&&last.plainLen>=256<<10 {limit=last.plain+min(last.plainLen,end-last.out)}
  ahead:=&zipAhead{ra:base,size:limit}
  if ma958Mode.Load()!=0&&j==i+1&&last.kind==zipSegStored&&n<=zipAheadBytes{
    at:=last.plain+(off-last.out)
    ahead.mu.Lock()
    defer ahead.mu.Unlock()
    span,err:=ahead.window(at,n)
    if err!=nil {return fmt.Errorf("%w: zip plaintext short at %d",errRepShort,at)}
    _,err=w.Write(span)
    return err
  }
  plain=ahead''')
q=q.replace('{"header-to-stored", stored[0].out - 23, 4096}', '''{"stored-64k", stored[1].out+31,min(64<<10,stored[1].outLen-31)},
                {"stored-512k", stored[1].out+41,min(512<<10,stored[1].outLen-41)},
                {"header-to-stored", stored[0].out - 23, 4096}''')
# Time/confirm only. Peak memory/bytes written remain separately observable.
(p/'src/zeros3.go').write_text(s[:a]+r+s[b:])
(p/'src/ma958_test.go').write_text(q)
