from pathlib import Path
import sys
a,b=map(Path,sys.argv[1:]);s=a.read_text()
i=s.index('func txnUnitsOf(');j=s.index('// readTxnUnits returns',i)
v=s[i:j];p='units = append(units, us...)'
assert v.count(p)==1
v=v.replace(p,'''// readTxnUnits returns private storage. Do not copy the
            // first roster into another slice just to append it.
            if len(units)==0{
                units=us
            }else{
                units=append(units,us...)
            }''')
b.write_text(s[:i]+v+s[j:])
