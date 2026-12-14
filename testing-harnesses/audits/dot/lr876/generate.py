from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
old='''		for r := 0; r < 4; r++ {
			arms := []int{0, 1}
			if r%2 != 0 {
				arms = []int{1, 0}
			}'''
new='''		orders:=[][]int{{0,1,2},{2,0,1},{1,2,0},{0,2,1},{1,0,2},{2,1,0}}
        for r,arms:=range orders{'''
assert s.count(old)==1
s=s.replace(old,new)
assert s.count('if arm == 0 {')==1
s=s.replace('if arm == 0 {','if arm != 1 {')
s=s.replace('LR875_RESULT','LR876_RESULT').replace('cpu_ns=%d alloc=%d\\n','cpu_ns=%d alloc=%d gcs=%d gc_pause_ns=%d\\n').replace('m1.TotalAlloc-m0.TotalAlloc)','m1.TotalAlloc-m0.TotalAlloc,m1.NumGC-m0.NumGC,m1.PauseTotalNs-m0.PauseTotalNs)')
b.write_text(s)
