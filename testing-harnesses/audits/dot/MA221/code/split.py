from pathlib import Path
import sys
f=Path(sys.argv[1]);s=f.read_text()
i=s.index('func bundleSort1221(')
j=s.index('func planBundleChunks(',i)
a,p,b=s[:i],s[i:j],s[j:]
old='''	var next,end [4096]uint32'''
new='''	if !bundlePartition1221(rows) { slices.SortFunc(rows,bundleChunkOrder) }
}

func bundlePartition1221(rows []bundleChunkDesc) bool {
	var next,end [4096]uint32'''
assert p.count(old)==1
p=p.replace(old,new)
x='''			slices.SortFunc(rows,bundleChunkOrder)
			return
		}
		next[j]'''
assert p.count(x)==1
p=p.replace(x,'''			return false
		}
		next[j]''')
x='''		begin=stop
	}
}'''
assert p.count(x)==1
p=p.replace(x,'''		begin=stop
	}
	return true
}''')
p=p.replace('rows[(i-1)*(len(rows)-1)/63],rows[i*(len(rows)-1)/63]',
'''rows[uint64(i-1)*uint64(len(rows)-1)/63],rows[uint64(i)*uint64(len(rows)-1)/63]''')
f.write_text(a+p+b)
