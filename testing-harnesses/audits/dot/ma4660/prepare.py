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
out.write_text(s)
