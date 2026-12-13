from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
start=s.index('func projectionHintPositions('); end=s.index('\n}\n',start)+3
old=s[start:end]
Path(sys.argv[3]).write_text('package main\n'+old.replace('func projectionHintPositions(', 'func ma2696OldHintPositions('))
n=old.replace('projectionHintPositions(a, b []byte, width, leaf int)', 'appendProjectionHintPositions(out []projectionPosition, a, b []byte, width, leaf int)').replace('\n\tvar out []projectionPosition','')
first=n.index('\n\tseen :=')
n=n[:first]+'''
	if len(a) == 0 {
		return out
	}
	if len(b) == 0 {
		for at:=0; at<len(a); at+=width {
			out=append(out,projectionPosition{leaf,at/width})
		}
		return out
	}
	if len(a) <= 8*width && len(b) <= 8*width {
		// Each right item can cancel only one left item, even when
		// truncated digests repeat within this leaf.
		var used uint8
		for at:=0; at<len(a); at+=width {
			matched:=false
			for j,off:=0,0; off<len(b); j,off=j+1,off+width {
				mask:=uint8(1)<<uint(j)
				if used&mask==0 && bytes.Equal(a[at:at+width],b[off:off+width]) {
					used|=mask
					matched=true
					break
				}
			}
			if !matched {
				out=append(out,projectionPosition{leaf,at/width})
			}
		}
		return out
	}
'''+n[first:]
s=s[:start]+n+s[end:]
for dest,a,b in [('absent','a','b'),('present','b','a')]:
 old=f'append({dest}, projectionHintPositions({a}, {b}, lw, id)...)'
 assert s.count(old)==1
 s=s.replace(old,f'appendProjectionHintPositions({dest}, {a}, {b}, lw, id)')
Path(sys.argv[2]).write_text(s)
