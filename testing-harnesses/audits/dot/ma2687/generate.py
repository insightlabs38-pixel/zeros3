from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
p=s.index('func parseBundleManifestPlan(')
q=s.index('\n}\n',p)+3
v=s[p:q]
split=v.index('\tif m.ManifestFormatVersion')
assert v.count('func parseBundleManifestPlan(')==1
v=v[:split]+'''\treturn validateBundleManifestPlan(uuid, m, plan)
}

func validateBundleManifestPlan(uuid string, m manifestV1, plan *[]bundleChunkDesc) (manifestV1, error) {
'''+v[split:]
s=s[:p]+v+s[q:]
p=s.index('func (s *Store) readBundleManifest(')
q=s.index('\n}\n',p)+3
v=s[p:q]
stock=v.replace('func (s *Store) readBundleManifest(', 'func (s *Store) ma2687StockReadBundleManifest(')
Path(sys.argv[3]).write_text('package main\n\n'+stock)
v=v.replace('m, data, err := s.readManifestSHA(r.uuid, r.sha)', 'data, proven, err := s.loadManifestBytesV(r.uuid, r.sha, nil)\n\tvar m manifestV1')
v=v.replace('\tif len(data) > maxBundleManifest', '''\tif err := unmarshalManifest(data, &m); err != nil {
\t\treturn nil, manifestV1{}, manifestUnavailable(fmt.Errorf("manifest %s is corrupt: %w", r.uuid, err))
\t}
\tif len(data) > maxBundleManifest''')
v=v.replace('\tif _, err := parseBundleManifest(r.uuid, data, r.sha); err != nil {','''\t// The pack reader already checked the digest; loose fallback has not.
\tif !proven && sha256.Sum256(data) != r.sha {
\t\treturn nil, m, bundleErr("manifest %s does not match its recorded sha256", r.uuid)
\t}
\tif _, err := validateBundleManifestPlan(r.uuid, m, nil); err != nil {''')
assert v!=s[p:q] and 'parseBundleManifest(' not in v
s=s[:p]+v+s[q:]
Path(sys.argv[2]).write_text(s)
