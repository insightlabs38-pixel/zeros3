#!/usr/bin/env python3
from pathlib import Path
import sys
p=Path(sys.argv[1]); a=p.read_text(); flags=set(sys.argv[3].split(',')) if len(sys.argv)>3 else set()
def replace(old,new):
 global a
 assert a.count(old)==1,(a.count(old),old[:130])
 a=a.replace(old,new)
if 'parse' in flags:
 start=a.index('func parseBundleManifest(')
 stop=a.index('\nfunc appendManifestChunks',start)
 src=a[start:stop]
 point=src.index('\n\tif m.ManifestFormatVersion')
 verify=src[point:].replace('return m, bundleErr(', 'return bundleErr(').replace('return m, nil','return nil')
 new=src[:point]+'''
 return m, validateBundleManifestFields(uuid, m)
}

func validateBundleManifestFields(uuid string, m manifestV1) error {'''+verify
 replace(src,new)
 replace('''	if _, err := parseBundleManifest(r.uuid, data, r.sha); err != nil {
		return nil, m, err
	}
	return data, m, nil''','''	if sha256.Sum256(data) != r.sha {
		return nil, m, bundleErr("manifest %s does not match its recorded sha256", r.uuid)
	}
	if err := validateBundleManifestFields(r.uuid, m); err != nil {
		return nil, m, err
	}
	return data, m, nil''')
if 'proofwrite' in flags:
 replace('''// re-reading and re-validating each manifest. Full and delta bundles share
// this identical section.''','''// re-reading the exact bytes verified by the snapshot planner. Both callers
// supply only refs from a completed plan (the changes-only delta uses a subset).
// The digest is still checked against the newly read bytes before any write.''')
 replace('''		data, _, err := s.readBundleManifest(r)
		if err != nil {
			return err
		}
		rec := make([]byte, bundleManifestHdr)''','''		data, err := s.loadManifestBytes(r.uuid, r.sha)
		if err != nil {
			return fmt.Errorf("%w: %v", errManifestUnavailable, err)
		}
		if len(data) > maxBundleManifest || sha256.Sum256(data) != r.sha {
			// Preserve the original diagnostic precedence using these same bytes.
			var m manifestV1
			if e := unmarshalManifest(data, &m); e != nil {
				return fmt.Errorf("%w: manifest %s is corrupt: %v", errManifestUnavailable, r.uuid, e)
			}
			if len(data) > maxBundleManifest {
				return bundleErr("manifest %s of %d bytes is too large for a bundle", r.uuid, len(data))
			}
			return bundleErr("manifest %s does not match its recorded sha256", r.uuid)
		}
		rec := make([]byte, bundleManifestHdr)''')
if 'headers' in flags:
 lo=a.index('func (s *Store) writeBundleManifestRecords(');hi=a.index('// exportBundleFile',lo)
 sub=a[lo:hi]
 f='''w io.Writer, refs []bundleManifestRef) error {
	for _, r := range refs {'''
 assert f in sub
 sub=sub.replace(f,'''w io.Writer, refs []bundleManifestRef) error {
	rec := make([]byte, bundleManifestHdr)
	for _, r := range refs {''',1)
 lo1=sub.index('\n\t\trec := make([]byte, bundleManifestHdr)');sub=sub[:lo1]+sub[lo1:].replace('\n\t\trec := make([]byte, bundleManifestHdr)','',1)
 f='''	comp := newCompressor(compress)
	for _, c := range plan {'''
 assert f in sub
 sub=sub.replace(f,'''	comp := newCompressor(compress)
	rec := make([]byte, bundleChunkHdr)
	for _, c := range plan {''',1).replace('\n\t\trec := make([]byte, bundleChunkHdr)','',1)
 a=a[:lo]+sub+a[hi:]
if 'buf' in flags:
 replace('''	bw := bufio.NewWriterSize(tmp, 1<<20)
	if st, err = write(bw); err != nil {''','''	bw := bufio.NewWriterSize(tmp, 128<<10)
	if st, err = write(bw); err != nil {''')
if 'sha' in flags:
 lo=a.index('func bundleManifestRefs('); hi=a.index('// BundleStats describes',lo)
 sub=a[lo:hi].replace('decodeHexSHA256(', 'decodeBundleSHA256(')
 assert sub.count('decodeBundleSHA256(')==3
 sub="""// Fixed-width bundle digests normally decode directly into their value.
 // Route noncanonical lengths and bad hex through the shared diagnostic.
 func decodeBundleSHA256(s string) ([32]byte, error) {
  var out [32]byte
  if len(s) == sha256.Size*2 {
   if _, err := hex.Decode(out[:], []byte(s)); err == nil {
    return out, nil
   }
  }
  return decodeHexSHA256(s)
 }

"""+sub
 a=a[:lo]+sub+a[hi:]
if 'refmap' in flags:
 lo=a.index('func bundleManifestRefs(');hi=a.index('// parseBundleManifest',lo); old=a[lo:hi]
 replace(old,old.replace('seen := make(map[string]string, len(d.Entries))','seen := make(map[string]string, min(len(d.Entries), 1024))'))
Path(sys.argv[2]).write_text(a)
