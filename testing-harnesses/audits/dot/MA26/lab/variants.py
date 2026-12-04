from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text();flags=sys.argv[3].split(',')
def replace(a,b):
 global s
 assert s.count(a)==1,(s.count(a),a[:100])
 s=s.replace(a,b)
def within(start,end,a,b):
 global s
 i=s.index(start);j=s.index(end,i);v=s[i:j]
 assert v.count(a)==1,(v.count(a),a[:100])
 s=s[:i]+v.replace(a,b)+s[j:]
if 'digest' in flags:
 replace('func (s *Store) decodeStoredSnapshot(data []byte, notePage func([32]byte)) (snapshotDescriptorV1, []byte, error) {','''// portableSnapshotDigest hashes exactly the canonical frame, without
// allocating a second payload-sized frame for descriptor-only readers.
func portableSnapshotDigest(d snapshotDescriptorV1) ([32]byte,error) {
	var out [32]byte
	p,e:=json.Marshal(d)
	if e!=nil {return out,e}
	if len(p)>maxSnapshotPayload {
		return out,fmt.Errorf("snapshot descriptor payload of %d bytes exceeds max %d",len(p),maxSnapshotPayload)
	}
	var head [snapshotHeaderSize]byte
	copy(head[:4],snapshotMagic)
	binary.BigEndian.PutUint16(head[4:6],snapshotFormatVersion)
	binary.BigEndian.PutUint32(head[6:10],uint32(len(p)))
	var crc [4]byte
	sum:=crc32.Update(crc32.Checksum(head[:],castagnoliTable),castagnoliTable,p)
	binary.BigEndian.PutUint32(crc[:],sum)
	h:=sha256.New()
	h.Write(head[:]);h.Write(p);h.Write(crc[:]);h.Sum(out[:0])
	return out,nil
}

func (s *Store) decodeStoredSnapshot(data []byte,notePage func([32]byte)) (snapshotDescriptorV1,[]byte,error) {
	return s.decodeStoredSnapshotMode(data,notePage,true)
}

func (s *Store) decodeStoredSnapshotMode(data []byte, notePage func([32]byte), portable bool) (snapshotDescriptorV1, []byte, error) {''')
 within('func (s *Store) decodeStoredSnapshotMode(', 'func (s *Store) publishSnapshot(', '''		d, err := decodeSnapshotDescriptor(data)
		return d, data, err''','''		d, err := decodeSnapshotDescriptor(data)
		if !portable {
			return d,nil,err
		}
		return d, data, err''')
 within('func (s *Store) decodeStoredSnapshotMode(', 'func (s *Store) publishSnapshot(','''	legacy, err := encodeSnapshotDescriptor(d)''','''	if !portable {
		digest,e:=portableSnapshotDigest(d)
		if e!=nil||digest!=i.legacy {
			return d,nil,fmt.Errorf("%w: paged snapshot disagrees with its portable identity",errSnapshotCorrupt)
		}
		return d,nil,nil
	}
	legacy, err := encodeSnapshotDescriptor(d)''')
 replace('d, _, derr := s.decodeStoredSnapshot(data, notePage)','d, _, derr := s.decodeStoredSnapshotMode(data, notePage, false)')
 replace('d, _, _, err := s.readSnapshotFrameStat(id)','d, _, _, err := s.readSnapshotFrameStatMode(id,false)')
 replace('d, _, fi, err := s.readSnapshotFrameStat(id)','d, _, fi, err := s.readSnapshotFrameStatMode(id,false)')
 replace('func (s *Store) readSnapshotFrameStat(id string) (snapshotDescriptorV1, []byte, os.FileInfo, error) {','''func (s *Store) readSnapshotFrameStat(id string) (snapshotDescriptorV1, []byte,os.FileInfo,error) {
	return s.readSnapshotFrameStatMode(id,true)
}

func (s *Store) readSnapshotFrameStatMode(id string, portable bool) (snapshotDescriptorV1, []byte, os.FileInfo, error) {''')
 replace('d, legacy, err := s.decodeStoredSnapshot(data, nil)','d, legacy, err := s.decodeStoredSnapshotMode(data, nil, portable)')
if 'boundio' in flags or 'statio' in flags:
 fromblock='''	fi, err := os.Stat(path)
	var data []byte
	if err == nil {
		data, err = readBoundedFile(path, maxSnapshotPayload+snapshotHeaderSize+4)
	}'''
 if 'boundio' in flags:
  body='''	var fi os.FileInfo
	var data []byte
	in,err:=os.Open(path)
	if err==nil {
		fi,err=in.Stat()
		if err==nil {
			const limit=maxSnapshotPayload+snapshotHeaderSize+4
			var buf bytes.Buffer
			if n:=fi.Size();n>=0&&n<=limit {buf.Grow(int(n)+512)}
			_,err=buf.ReadFrom(io.LimitReader(in,limit+1))
			data=buf.Bytes()
		}
		in.Close()
	}'''
 else:
  body='''	var fi os.FileInfo
	var data []byte
	in,err:=os.Open(path)
	if err==nil {
		fi,err=in.Stat()
		if err==nil {
			data,err=io.ReadAll(io.LimitReader(in,maxSnapshotPayload+snapshotHeaderSize+5))
		}
		in.Close()
	}'''
 replace(fromblock,body)
if 'scanbuf' in flags or 'scanonce' in flags:
 start,end='func inspectJournal(', 'rep.ValidFrames, rep.ValidEnd, rep.LastSeq'
 if 'scanonce' in flags:
  within(start,end,'''	h := sha256.New()
	if _, err := io.Copy(h, io.NewSectionReader(f, 0, st.Size())); err != nil {
		return nil, err
	}
	rep.SHA256 = hex.EncodeToString(h.Sum(nil))''','''	h := sha256.New()
	tracker:=&inspectJournalDigest{base:f,until:st.Size(),h:h}
	var inspectReader io.ReaderAt=tracker''')
 else:
  within(start,end,'''	rep.SHA256 = hex.EncodeToString(h.Sum(nil))
	grouped''','''	rep.SHA256 = hex.EncodeToString(h.Sum(nil))
	var inspectReader io.ReaderAt=f
	grouped''')
 if 'scanbuf' in flags:
  within(start,end,'grouped := slices.Contains','inspectReader = &inspectJournalReadAhead{source:inspectReader, end:st.Size()}\n\tgrouped := slices.Contains')
 for call in ['journalGroupHeader(f)', 'scanJournalGroups(f,', 'scanJournalRange(f,']:
  within(start,end,call,call.replace('(f','(inspectReader'))
 if 'scanonce' in flags:
  replace('\trep.ValidFrames, rep.ValidEnd, rep.LastSeq, rep.Damage = sc.Frames, sc.ValidEnd, sc.LastSeq, sc.Damage','''	if tracker.pos != st.Size() {
		// A short/non-contiguous scan (including a diagnostic early
		// stop) does not certify a whole-file hash. Retain the original
		// bounded hash pass in that case.
		h.Reset()
		if _, e:=io.Copy(h,io.NewSectionReader(f,0,st.Size()));e!=nil{return nil,e}
	}
	rep.SHA256=hex.EncodeToString(h.Sum(nil))
	rep.ValidFrames, rep.ValidEnd, rep.LastSeq, rep.Damage = sc.Frames, sc.ValidEnd, sc.LastSeq, sc.Damage''')
  replace('func inspectJournal(root string) (*journalReport, error) {','''type inspectJournalDigest struct {
	base io.ReaderAt
	until,pos int64
	h hash.Hash
}
func(d *inspectJournalDigest) ReadAt(p []byte,off int64)(int,error) {
	n,e:=d.base.ReadAt(p,off)
	end:=min(off+int64(n),d.until)
	if off<=d.pos&&end>d.pos {
		d.h.Write(p[d.pos-off:end-off])
		d.pos=end
	}
	return n,e
}

func inspectJournal(root string) (*journalReport, error) {''')
 if 'scanbuf' in flags:
  replace('func inspectJournal(root string) (*journalReport, error) {','''type inspectJournalReadAhead struct {
	source io.ReaderAt
	end,at int64
	buf []byte
}
func(r *inspectJournalReadAhead) ReadAt(out []byte,off int64)(int,error) {
	const maxBlock = 128 << 10
	if len(out)==0||off<0||off>=r.end||len(out)>maxBlock {
		return r.source.ReadAt(out,off)
	}
	if off>=r.at && off+int64(len(out))<=r.at+int64(len(r.buf)) {
		copy(out,r.buf[off-r.at:])
		return len(out),nil
	}
	want:=int(min(int64(maxBlock),r.end-off))
	if cap(r.buf)<want {
		r.buf=make([]byte,want)
	}
	r.buf=r.buf[:want]
	n,e:=r.source.ReadAt(r.buf,off)
	r.at,r.buf=off,r.buf[:n]
	k:=copy(out,r.buf)
	if k==len(out){return k,nil}
	if e==nil{e=io.EOF}
	return k,e
}
func inspectJournal(root string) (*journalReport, error) {''')
Path(sys.argv[2]).write_text(s)
