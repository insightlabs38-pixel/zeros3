from pathlib import Path
import sys
src,dest=map(Path,sys.argv[1:])
s=src.read_text().replace('var ma771Slab, ma771Arena bool\n\n','')
a=s.index('func decodeMetadataPage(');b=s.index('const (\n\tmetadataArchiveName',a)
p=s[a:b]
old='''	var objects []objectEntry
	if level == 0 && ma771Slab {
		objects = make([]objectEntry, count)
	}
	var arena []byte
	if ma771Arena {
		arena = make([]byte, 0, min(len(data), count*48, 8192))
	}'''
new='''	var objects []objectEntry
	if level == 0 {
		objects = make([]objectEntry, count)
	}
	// Rows own key bytes after the frame is reused. Cap each row at
	// its own length; growing the arena never overwrites earlier rows.
	arena := make([]byte, 0, min(len(data), count*48, 8192))'''
assert p.count(old)==1;p=p.replace(old,new)
a2=p.index('		var key []byte\n\t\tif ma771Arena')
b2=p.index('		value :=',a2)
p=p[:a2]+'''		at := len(arena)
		arena = append(arena, last[:shared]...)
		arena = append(arena, r.take(suffix)...)
		key := arena[at:len(arena):len(arena)]
'''+p[b2:]
a2=p.index('			if ma771Slab')
b2=p.index('		} else {\n\t\t\tif len(value)',a2)
p=p[:a2]+'''			e := &objects[i]
			if err := g.decodeObjectInto(value, e); err != nil {
				return 0, nil, err
			}
			item.object = e
'''+p[b2:]
assert 'ma771' not in p
dest.write_text(s[:a]+p+s[b:])
