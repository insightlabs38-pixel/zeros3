from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
m='bundleReadFull(hr, r.payload, fmt.Sprintf("chunk %x payload", sum))'
assert s.count(m)==2
s=s.replace(m,'ma3032ReadPayload(hr, r.payload, sum)')
m='// bundleReadN reads n bytes'
assert s.count(m)==1
s=s.replace(m,'''var ma3032Lazy atomic.Bool

func ma3032ReadPayload(r io.Reader, p []byte, sum [32]byte) error {
	if !ma3032Lazy.Load() {
		return bundleReadFull(r,p,fmt.Sprintf("chunk %x payload",sum))
	}
	if _,err:=io.ReadFull(r,p);err!=nil {
		if err==io.EOF || err==io.ErrUnexpectedEOF {return bundleErr("truncated chunk %x payload",sum)}
		return err
	}
	return nil
}

'''+m,1)
Path(sys.argv[2]).write_text(s)
