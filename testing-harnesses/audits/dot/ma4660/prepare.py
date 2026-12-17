from pathlib import Path
import sys
base,out=map(Path,sys.argv[1:])
s=base.read_text().replace('4646','4660')
a='func TestMA4660Ext4PackAlignment(t *testing.T) {'
b='''func TestMA4660FormatAwarePackAlignment(t *testing.T) {
 for _, format := range []string{"1","2"} {
  t.Run("v"+format,func(t *testing.T){
   t.Setenv("ZEROS3_PACK_FORMAT",format)
   runFormatAwarePack4660(t,format)
  })
 }
}
func runFormatAwarePack4660(t *testing.T,format string) {'''
assert s.count(a)==1
s=s.replace(a,b)
a='''			s, e := OpenStore(root)
			must(e)
			defer s.Close()'''
b=a+'''
           if s.packFormatV2()!=(format=="2"){t.Fatal("wrong native pack writer",format)}
           framing:=int(s.newPackRecordBytes())'''
assert s.count(a)==1
s=s.replace(a,b)
a='''				st, e := f.Stat()
				must(e)'''
b=a+'''
                predicted:=int64(packHeaderSize+packFooterSize+framing*len(records))
                for _,r:=range records{predicted+=int64(len(r.data))}
                if st.Size()!=predicted{t.Fatal("format-aware ceiling arithmetic",format,predicted,st.Size())}'''
assert s.count(a)==1
s=s.replace(a,b)
s=s.replace('len(records[end].data) + packRecordHeaderSize + packIndexEntrySize','len(records[end].data) + framing')
s=s.replace('if shape == "tiny" && plan.width ==','if format == "2" && shape == "tiny" && plan.width ==')
s=s.replace('MA4660 shape=%s width=', 'MA4660 format=%s shape=%s width=').replace('shape, plan.width, plan.budget','format, shape, plan.width, plan.budget')
old='''for _, plan := range []struct{ width, budget int }{
				{8, 0}, {10, 0}, {11, 0}, {16, 0}, {21, 0}, {32, 0}, {64, 0}, {1024, 0}, {0, 4096}, {0, 16384},
			} {'''
new='''for _, plan := range []struct{ width, budget int; elastic bool }{
				{8, 0, false}, {10, 0, false}, {11, 0, false}, {16, 0, false},
				{21, 0, false}, {32, 0, false}, {64, 0, false}, {1024, 0, false},
				{0, 4096, false}, {0, 4096, true}, {0, 8192, false}, {0, 16384, false},
			} {'''
assert s.count(old)==1
s=s.replace(old,new)
old='end := at'
new='''end := at
                    budget:=plan.budget
                    if plan.elastic {
                        first:=packHeaderSize+packFooterSize+len(records[at].data)+framing
                        if first>budget {budget=(first+int(fs.Bsize)-1)/int(fs.Bsize)*int(fs.Bsize)}
                    }'''
assert s.count(old)==1
s=s.replace(old,new)
s=s.replace('fill+next > plan.budget','fill+next > budget').replace('fill > plan.budget','fill > budget').replace('logical > int64(plan.budget)','logical > int64(budget)')
s=s.replace('budget=%d files=%d ','budget=%d elastic=%t files=%d ').replace('format, shape, plan.width, plan.budget, files','format, shape, plan.width, plan.budget, plan.elastic, files')
out.write_text(s)
