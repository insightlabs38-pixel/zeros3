from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text();d=Path(__file__).parent
needle='// ---- volume bundles -----------------------------------------------------------'
i=s.index(needle,s.index('func (s *Store) VolumeDigest('));s=s[:i]+(d/'checksum.go.txt').read_text()+'\n'+s[i:]
s=s.replace('(-endpoint URL; not import, digest, bundle-import and import-diff).','(-endpoint URL; not import, digest, checksum, bundle-import and import-diff).',1)
needle='  digest [-gen N] VOLUME                               SHA-256 of the bytes (reads the whole volume)'
assert s.count(needle)==1
s=s.replace(needle,needle+'\n  checksum [-gen N] [-offset N] [-length N] VOLUME    advisory CRC32C; skips sparse zero ranges (offline)',1)
needle='\targ := f.Arg(0)\n\twantArg, writes, creates := true, false, false'
assert s.count(needle)==1
s=s.replace(needle,'''	if cmd=="checksum" {
		specified:=false;f.Visit(func(x *flag.Flag){if x.Name=="length"{specified=true}})
		if !specified{length=-1}
		if *endpoint!=""{volFail(errors.New("volume checksum: requires an offline store"))}
	}
'''+needle,1)
needle='case "show", "generations", "read", "extents", "digest", "export", "bundle-export", "checkout", "changes", "export-diff":'
assert s.count(needle)==1
s=s.replace(needle,needle.replace('"digest",','"digest", "checksum",'),1)
needle='\tcase "read", "extents", "digest":\n\t\tif cmd == "digest" {'
assert s.count(needle)==1
s=s.replace(needle,'''	case "checksum":
		rd,err:=s.VolumeOpenReader(arg,a.gen);if err!=nil{return err};defer rd.Close()
		if a.length==-1 && a.off<=rd.Size(){a.length=rd.Size()-a.off}
		out,err:=rd.VolumeCRC32C(context.Background(),a.off,a.length)
		if err==nil{volPrint(out)};return err
'''+needle,1)
Path(sys.argv[2]).write_text(s)
