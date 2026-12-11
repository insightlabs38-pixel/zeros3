from pathlib import Path
import sys
p=Path(sys.argv[1])
s=p.read_text()
def replace(before,after):
 global s
 assert s.count(before)==1, before
 s=s.replace(before,after)
replace('func (s *Store) prepareDeferred(man manifestV1, ing *ingestResult) (id string, sum [32]byte, recs []segRecord, ok bool, err error) {\n\tdata, err := s.marshalManifest(man)\n\tif err != nil {\n\t\treturn "", sum, nil, false, err\n\t}', 'func (s *Store) prepareDeferred(man manifestV1, ing *ingestResult, data []byte) (id string, sum [32]byte, recs []segRecord, ok bool, err error) {')
replace('\tpath := filepath.Join(s.root, "manifests", m.ManifestUUID+".json")\n\tif err := writeFileDurable', '\treturn s.writeManifestFile(m, data, sum)\n}\n\n// writeManifestFile writes an already encoded, pinned manifest.\nfunc (s *Store) writeManifestFile(m manifestV1, data []byte, sum [32]byte) (string, [32]byte, error) {\n\tpath := filepath.Join(s.root, "manifests", m.ManifestUUID+".json")\n\tif err := writeFileDurable')
replace('// publishManifestJoined publishes', '''// publishLargeManifest publishes a manifest already found to exceed the segment limit.
func (s *Store) publishLargeManifest(man manifestV1, data []byte) (string, [32]byte, error) {
	defer s.maintTouch()
	sum := sha256.Sum256(data)
	s.mpinManifest(man.ManifestUUID, sum, man.ObjectSHA256)
	return s.writeManifestFile(man, data, sum)
}

// publishManifestJoined publishes''')
replace('func (s *Store) publishManifestJoined(man manifestV1, ing *ingestResult) (id string, sum [32]byte, err error) {\n\tif ss', '''func (s *Store) publishManifestJoined(man manifestV1, ing *ingestResult, large []byte) (id string, sum [32]byte, err error) {
	publish := func() (string, [32]byte, error) {
		if large != nil {
			return s.publishLargeManifest(man, large)
		}
		return s.publishManifest(man)
	}
	if ss''')
replace('\t\tdata, merr := s.marshalManifest(man)\n\t\tif merr != nil {\n\t\t\tss.Abort()\n\t\t\treturn "", sum, merr\n\t\t}\n\t\tsum = sha256.Sum256(data)', '''		data := large
		if data == nil {
			var merr error
			data, merr = s.marshalManifest(man)
			if merr != nil {
				ss.Abort()
				return "", sum, merr
			}
		}''')
a=s.index('func (s *Store) publishManifestJoined(')
b=s.index('\n}\n',a)+3
seg=s[a:b]
assert seg.count('id, sum, err = s.publishManifest(man)')==3
seg=seg.replace('id, sum, err = s.publishManifest(man)','id, sum, err = publish()')
seg=seg.replace('id, sum, err = publish()','id, sum, err = s.publishLargeManifest(man, data)',1)
seg=seg.replace('\t\ts.mpinManifest', '\t\tsum = sha256.Sum256(data)\n\t\ts.mpinManifest',1)
s=s[:a]+seg+s[b:]
replace('\tif !alreadyOrdered && i.upload == "" && s.txnOn()', '\tvar large []byte\n\tif !alreadyOrdered && i.upload == "" && s.txnOn()')
replace('\t\tid, sum, recs, ok, err = s.prepareDeferred(i.man, i.ingested)', '''		data, merr := s.marshalManifest(i.man)
		if merr != nil {
			return nil, fmt.Errorf("manifest publish failed: %w", merr)
		}
		id, sum, recs, ok, err = s.prepareDeferred(i.man, i.ingested, data)''')
replace('\t}\n\tif i.ingested != nil {\n\t\tid, sum, err = s.publishManifestJoined(i.man, i.ingested)\n\t} else {', '''		large = data
	}
	if i.ingested != nil {
		id, sum, err = s.publishManifestJoined(i.man, i.ingested, large)
	} else if large != nil {
		id, sum, err = s.publishLargeManifest(i.man, large)
	} else {''')
p.write_text(s)
