from pathlib import Path
import re
d=Path(__file__).parent
s=Path('/tmp/zs-resume/studies/1971/regression_test.go').read_text()
a=s[s.index('type hudiStat1971'):s.index('var hudiTimeline1971')]
a=a.replace('1971','Native')
b=s[s.index('func hudiClosure1971'):s.index('func TestBacklogReferenceHudiTimeline1971')].replace('1971','Native')
b=b.replace('func hudiClosureNative(root, cut string)', 'func hudiClosureNative(src hudiNativeSource)')
b=b.replace('hudiEventsNative(root, cut)','hudiEventsNative(src)')
b=b.replace('path, e := hudiRelativeNative(w.path)','filePath, e := hudiRelativeNative(w.path)')
b=b.replace('filepath.ToSlash(filepath.Dir(path)), filepath.Base(path)','path.Dir(filePath), path.Base(filePath)')
b=b.replace('cur.Logs, path','cur.Logs, filePath').replace('Base: path','Base: filePath').replace('sizes[path]','sizes[filePath]')
b=b.replace('st, e := os.Stat(filepath.Join(root, p))\n\t\tif e != nil || !st.Mode().IsRegular() || st.Size() < sizes[p]', 'st, e := src.r.Stat(src.name(p))\n\t\tif e != nil || st.Type != 0 || st.Size < sizes[p]')
b=b.replace('for _, v := range ev {','for _, v := range ev {\n if e:=src.ctx.Err();e!=nil{return nil,nil,nil,e}')
(d/'generated-core.txt').write_text(a+'\n'+b)
