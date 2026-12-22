from pathlib import Path
import sys
src,dst,*flags=sys.argv[1:]
s=Path(src).read_text()
lo=s.index("func repDXnewOffCoderAt(")
hi=s.index("func (oc *repDXstreamOffCoder) put(",lo)
f=s[lo:hi]
if "hash" in flags:
 old="scratch := make([]byte, 64<<10)"
 assert f.count(old)==1
 f=f.replace(old,old+"\n\th := sha256.New()").replace("h := sha256.New()\n\t\t\t\th.Write","h.Reset()\n\t\t\t\th.Write")
if "section" in flags:
 old="scratch := make([]byte, 64<<10)"
 assert f.count(old)==1
 f=f.replace(old,old+"\n\tvar section io.SectionReader")
 old='if _, err := io.CopyBuffer(h, io.NewSectionReader(masked, o, end[i]-o), scratch); err != nil {'
 assert f.count(old)==1
 f=f.replace(old,"section = *io.NewSectionReader(masked, o, end[i]-o)\n\t\t\t\tif _, err := io.CopyBuffer(h, &section, scratch); err != nil {")
if "fixed" in flags:
 old="for i, o := range tb.list {\n\n"
 assert f.count(old)==1
 f=f.replace(old,"header := [3]byte{'O', byte(t), byte(t >> 8)}\n\t\t\tfor i, o := range tb.list {\n")
 f=f.replace("h.Write([]byte{'O', byte(t), byte(t >> 8)})","h.Write(header[:])")
Path(dst).write_text(s[:lo]+f+s[hi:])

