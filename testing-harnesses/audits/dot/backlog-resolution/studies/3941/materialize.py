from pathlib import Path
import sys,subprocess,difflib
p=Path(__file__).parent;old=Path(sys.argv[1]).read_text();s=old
def replace(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
replace('  import [-size N] [-block N] FILE|-                   new volume from a raw image (holes are kept)','''  import [-size N] [-block N] FILE|-                   new volume from a raw image (holes are kept)
  import -allocated-host [-expected-sha256 SHA] [-block N] FILE
                                                       Linux logical allocated ranges, including unwritten blocks''')
replace('\tminLive := f.Int("min-live", 50, "compact: percent of an extent that must still be mapped")','''\tminLive := f.Int("min-live", 50, "compact: percent of an extent that must still be mapped")
 allocatedHost:=f.Bool("allocated-host",false,"import: Linux logical allocated ranges, including unwritten regions")
 expectedSHA:=f.String("expected-sha256","","allocated-host: independently expected complete logical SHA-256")''')
replace('\tva := volArgs{gen: *gen, base: *base, expect: *expect, size: int64(size), off: int64(off), length: int64(length),',''' var sha *[32]byte
 explicitSHA:=false;f.Visit(func(x *flag.Flag){if x.Name=="expected-sha256"{explicitSHA=true}})
 if *allocatedHost && (cmd!="import"||arg=="-"||*endpoint!=""){volFail(errors.New("allocated-host requires local import from a regular file"))}
 if explicitSHA{
  if !*allocatedHost{volFail(errors.New("expected-sha256 requires allocated-host"))}
  b,e:=hex.DecodeString(*expectedSHA);if e!=nil||len(b)!=32{volFail(errors.New("expected-sha256 requires exactly 32 bytes"))}
  v:=[32]byte(b);sha=&v
 }
 if *allocatedHost && runtime.GOOS!="linux"{volFail(syscall.ENOSYS)}
 \tva := volArgs{allocatedHost:*allocatedHost,expectedSHA:sha,gen: *gen, base: *base, expect: *expect, size: int64(size), off: int64(off), length: int64(length),''')
replace('\tasNew             bool\n\n\tfrom, vol','\tasNew             bool\n allocatedHost bool\n expectedSHA *[32]byte\n\n\tfrom, vol')
replace('\tcase "import":\n\t\tif arg != "-" {\n\t\t\treturn root(s.VolumeImportFile(arg, a.geo))','''\tcase "import":
  if a.allocatedHost {
   if arg=="-"{return errors.New("allocated-host requires a regular file")}
   return root(s.VolumeImportFileAllocated(arg,a.geo,a.expectedSHA))
  }
\t\tif arg != "-" {
\t\t\treturn root(s.VolumeImportFile(arg, a.geo))''')
a=s.index('func runVolume(args []string) {');b=s.index('func (s *Store) volumeHeads()',a)
# Include the adjacent volArgs and import switch in one syntactically complete fragment.
b=s.index('// snapshotExportFlags adds the flags',b)
part=subprocess.check_output(['gofmt'],input=('package main\n\n'+s[a:b]).encode()).decode().split('package main\n',1)[1]
new=s[:a]+part.strip('\n')+'\n\n'+s[b:]
p.joinpath('native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),new.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go',n=3)))
