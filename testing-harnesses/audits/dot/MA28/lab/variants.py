#!/usr/bin/env python3
from pathlib import Path
import sys
a=Path(sys.argv[1]).read_text()
flags=set(sys.argv[3].split(',')) if len(sys.argv)>3 else set()
def replace(x,y,count=1):
 global a
 assert a.count(x)==count,(a.count(x),x[:150])
 a=a.replace(x,y)
reader='hr := &bundleHashReader{r: bufio.NewReaderSize(r, 1<<20), h: sha256.New()}'
if 'reader' in flags:
 replace(reader,reader.replace('1<<20','128<<10'),2)
if 'caps' in flags:
 replace('''	payload := make([]byte, cdcMaxChunkSize)
	decoded := make([]byte, cdcMaxChunkSize)''','''	var payload, decoded []byte''',2)
 prefix='''		if err := bundleReadFull(hr, payload[:stored], fmt.Sprintf("chunk %x payload", sum)); err != nil {'''
 replace(prefix,'''		if cap(payload) < int(stored) {
			payload = make([]byte, min(cdcMaxChunkSize, max(int(stored), 2*cap(payload))))
		}
		if (codec == packCodecDeflate || codec == packCodecPreset || isBlockedCodec(codec)) && cap(decoded) < int(logical) {
			decoded = make([]byte, min(cdcMaxChunkSize, max(int(logical), 2*cap(decoded))))
		}
'''+prefix,2)
if 'capsmax' in flags:
 for loName,hiName in [('func readBundle(r io.Reader','func inspectBundleHeader('),('func readDeltaBundleWithBase(','func inspectDeltaHeader(')]:
  lo=a.index(loName); hi=a.index(hiName,lo);sub=a[lo:hi]
  old="""	var uniqueBytes int64
	for _, c := range plan {
		uniqueBytes += int64(c.length)
	}"""
  assert sub.count(old)==1
  sub=sub.replace(old,"""	var uniqueBytes int64
	maxPlan := 0
	for _, c := range plan {
		uniqueBytes += int64(c.length)
		maxPlan = max(maxPlan, int(c.length))
	}""")
  sub=sub.replace('payload := make([]byte, cdcMaxChunkSize)\n\tdecoded := make([]byte, cdcMaxChunkSize)','var payload, decoded []byte')
  old="""		if err := bundleReadFull(hr, payload[:stored], fmt.Sprintf("chunk %x payload", sum)); err != nil {"""
  assert sub.count(old)==1
  sub=sub.replace(old,"""		if payload == nil {
			payload = make([]byte,maxPlan)
		}
		if (codec == packCodecDeflate || codec == packCodecPreset || isBlockedCodec(codec)) && decoded == nil {
			decoded = make([]byte,maxPlan)
		}
"""+old)
  a=a[:lo]+sub+a[hi:]
if 'records' in flags:
 replace('''		if err := bundleReadFull(hr, payload[:stored], fmt.Sprintf("chunk %x payload", sum)); err != nil {
			return BundleStats{}, err
		}''','''		if _, err := io.ReadFull(hr, payload[:stored]); err != nil {
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				err = bundleErr("truncated chunk %x payload", sum)
			}
			return BundleStats{}, err
		}''',2)
 replace('''		uuid := string(rec[:36])
		if !validSnapshotUUID(uuid) {''','''		uuid := ref.uuid
		if !bytes.Equal(rec[:36], []byte(uuid)) {
			uuid = string(rec[:36])
		}
		if !validSnapshotUUID(uuid) {''')
if 'manifest' in flags:
 replace('''func bundleReadN(r io.Reader, n int, what string) ([]byte, error) {
	const step = 1 << 20
	buf := make([]byte, 0, min(n, step))''','''func bundleReadN(r io.Reader, n int, what string) ([]byte, error) {
	return bundleReadNInto(r, nil, n, what, "")
}

// Keep the same first-allocation and incremental read caps when sourcing
// new storage. Callers that already own scratch may reuse it.
func bundleReadNInto(r io.Reader, buf []byte, n int, what, key string) ([]byte, error) {
	const step = 1 << 20
	if cap(buf) == 0 {
		buf = make([]byte, 0, min(n, step))
	} else {
		buf = buf[:0]
	}''')
 replace('''		if err := bundleReadFull(r, buf[len(buf):len(buf)+m], what); err != nil {
			return nil, err
		}''','''		if _, err := io.ReadFull(r, buf[len(buf):len(buf)+m]); err != nil {
			if err == io.EOF || err == io.ErrUnexpectedEOF {
				err = bundleErr("truncated %s%s", what, key)
			}
			return nil, err
		}''')
 replace('''func readBundleManifests(hr io.Reader, refs []bundleManifestRef, emit func(uuid string, data []byte) error) ([]bundleChunkDesc, error) {
	var plan []bundleChunkDesc''','''func readBundleManifests(hr io.Reader, refs []bundleManifestRef, emit func(uuid string, data []byte) error) ([]bundleChunkDesc, error) {
	var plan []bundleChunkDesc
	var scratch []byte''')
 replace('''		data, err := bundleReadN(hr, int(n), "manifest "+uuid)
		if err != nil {
			return nil, err
		}
		m, err := parseBundleManifest(uuid, data, ref.sha)''','''		data, err := bundleReadNInto(hr, scratch, int(n), "manifest ", uuid)
		if err != nil {
			return nil, err
		}
		scratch = data // callback bytes below are valid for the call only
		m, err := parseBundleManifest(uuid, data, ref.sha)''')
if 'import' in flags:
 replace('''		if sha256.Sum256(existing) != sha256.Sum256(data) {
			return fmt.Errorf("bundle import: manifest %s already exists with different content (identity collision)", uuid)''','''		if !bytes.Equal(existing, data) {
			return fmt.Errorf("bundle import: manifest %s already exists with different content (identity collision)", uuid)''')
if 'decoder' in flags:
 replace('''func inflateInto(dst, src, dict []byte, limit int) ([]byte, error) {
	st := infPool.Get().(*infState)
	defer infPool.Put(st)
	if len(dict)''','''func inflateInto(dst, src, dict []byte, limit int) ([]byte, error) {
	st := infPool.Get().(*infState)
	defer infPool.Put(st)
	return inflateIntoState(dst, src, dict, limit, st)
}

func inflateIntoState(dst, src, dict []byte, limit int, st *infState) ([]byte, error) {
	if len(dict)''')
 helper='''// A parse may decode many independent DEFLATE frames. Leave other pack
// codecs on their existing verification paths, and use the same exact
// inflater and SHA for this frame with owned per-parse work tables.
type bundleInflater struct {scratch *infState}

func (v *bundleInflater) close() {
	if v.scratch != nil {infPool.Put(v.scratch)}
}

func (v *bundleInflater) decode(codec byte, stored []byte, logical uint32, sum [32]byte, dst []byte) ([]byte,error) {
	if codec != packCodecDeflate {
		return decodePackPayload(codec,stored,logical,sum,dst)
	}
	if err := checkPackLengths(codec,uint32(len(stored)),logical);err!=nil{
		return nil,fmt.Errorf("chunk %x: %w",sum,err)
	}
	if cap(dst)<int(logical){dst=make([]byte,logical)}
	if v.scratch == nil {v.scratch=infPool.Get().(*infState)}
	data,err:=inflateIntoState(dst[:logical],stored,nil,int(logical),v.scratch)
	if err!=nil||len(data)!=int(logical) {
		return nil,fmt.Errorf("chunk %x: deflate payload is malformed or does not end at the declared length (%w)",sum,errChunkCorrupt)
	}
	if sha256.Sum256(data)!=sum{return nil,fmt.Errorf("chunk %x is corrupt (%w)",sum,errChunkCorrupt)}
	return data,nil
}

'''
 replace('func readBundle(r io.Reader, sink bundleSink) (BundleStats, error) {',helper+'''func readBundle(r io.Reader, sink bundleSink) (BundleStats, error) {''')
 replace('''	crec := make([]byte, bundleChunkHdr)
''','''	var inflater bundleInflater
	defer inflater.close()
	crec := make([]byte, bundleChunkHdr)
''',2)
 replace('data, err := decodePackPayload(codec, payload[:stored], logical, sum, decoded)','data, err := inflater.decode(codec, payload[:stored], logical, sum, decoded)',2)
Path(sys.argv[2]).write_text(a)
