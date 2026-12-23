import re
R=r'<<<<<<< [^\n]*\n(.*?)=======\n(.*?)>>>>>>> [^\n]*\n'
s=open('zeros3.go').read()
def pick(m):
    o,t=m[1],m[2]
    if 'zeros3ExportPath &&' in o: return o+'		return\n	}\n'+t
    if 'Export []string' in o: return o+t
    if 'd.Export = true, exportKinds' in o: return o+'	d.Volumes = volumeAPICaps()\n'
    if 'so do volume roots' in o: return '			x != volumeFeature && x != volExtFeature && x != volLogFeature // so do volume roots and logs, which no body record concerns\n'
    if 'x != authZN7Feature' in o: return o.replace('x != volExtFeature &&','x != volExtFeature && x != volLogFeature &&')
    if 'case "import-object"' in o: return o.replace('"resize", "fork"','"resize", "publish", "fork"')
    if 'err = s.volumeCommand(cmd, arg, va)' in t: return t
    raise SystemExit('unknown conflict:\n'+m[0][:800])
s=re.sub(R,pick,s,flags=re.S)
a='		keep: *keep, geo: VolumeGeometry{*block, *fanout}, out: *out, bucket: *bucket, key: *key, asNew: *asNew}\n'
assert s.count(a)==1; s=s.replace(a,a.replace('keep: *keep, ','keep: *keep, minLive: *minLive, ').replace('asNew: *asNew}','asNew: *asNew, tar: *tarOut}'))
open('zeros3.go','w').write(s)
def words(a,b):
    return a
for p in ('STATUS.md','docs/ARCHITECTURE.md','docs/ZEROS3_PROTOCOL.md'):
    s=open(p).read()
    def d(m):
        o,t=m[1],m[2]
        if '"export"' in o: return o.rstrip('\n')+',\n'+t
        if '| Store features' in o: return o.replace(' (DF148). `manifestpages`',' (DF148), `volumelog` one that has held a volume\'s flush log (DF149). `manifestpages`')
        if '| Volume root' in o: return o+''.join(l+'\n' for l in t.split('\n') if 'flush log' in l)
        if 'volextents' in o: return o+t[t.index('\n### Online volumes'):]
        return '<<<'+m[0]
    s=re.sub(R,d,s,flags=re.S); open(p,'w').write(s)
