from pathlib import Path
import hashlib,sys
raw=Path(sys.argv[1]).read_bytes()
assert hashlib.sha1(b"blob "+str(len(raw)).encode()+b"\0"+raw).hexdigest()=="5b26f4bbe9120694084db55cb7cb761681b8af66"
s=raw.decode()
def once(a,b):
    global s
    assert s.count(a)==1,a
    s=s.replace(a,b)
once('''type nsPageCache struct {
	shards [16]nsPageShard
	limit  int64
}''','''type nsPageCache struct {
	shards [16]nsPageShard
	limit  int64
    compact bool // explicitly sized at 1 MiB, using four shards
}''')
once('''return &nsPageCache{limit: limit << 20 / int64(len(nsPageCache{}.shards))}''','''// At 1 MiB, dividing the cache into 16 tends to fit only three
    // checked pages per shard. Nearby pages also concentrate on a
    // handful of the old shards; budget the same bytes in four.
    if limit==1{return &nsPageCache{limit:1<<18,compact:true}}
    return &nsPageCache{limit: limit << 20 / int64(len(nsPageCache{}.shards))}''')
once('''func (c *nsPageCache) shard(k nsPageKey) *nsPageShard {
	h := k.gen*0x9e3779b97f4a7c15''','''func (c *nsPageCache) shard(k nsPageKey) *nsPageShard {
    if c.compact {
        salt:=k.gen*0xff51afd7ed558ccd
        if k.hist{salt^=0xc4ceb9fe1a85ec53}
        x:=salt+uint64(k.page/4)*0x9e3779b97f4a7c15
        x=(x^(x>>30))*0xbf58476d1ce4e5b9
        x=(x^(x>>27))*0x94d049bb133111eb
        // Each four-page group maps to all four shards; salt the
        // permutation by generation and group to disperse strides.
        return &c.shards[((x^(x>>31))^uint64(k.page))&3]
    }
	h := k.gen*0x9e3779b97f4a7c15''')
Path(sys.argv[2]).write_text(s)
