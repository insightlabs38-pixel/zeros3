from pathlib import Path
import subprocess,sys
p=Path(sys.argv[2])
subprocess.run([sys.executable,str(Path(__file__).resolve().parents[1]/'ma2383'/'generate-test.py'),sys.argv[1],str(p)],check=True)
s=p.read_text()
def sub(a,b):
 global s
 assert s.count(a)==1,(a,s.count(a))
 s=s.replace(a,b)
sub('TestMA2383PriceMarkRefresh','TestMA2390QuietPriceRefresh')
sub('[]string{"stock-direct","refresh-direct","refresh-after-mark"}','[]string{"refresh-direct","refresh-after-mark"}')
sub('refresh:=lane!="stock-direct";ma2383Refresh.Store(refresh)\n   defer ma2383Refresh.Store(false)','refresh:=true')
sub('beforeStable:=ma2383Prices.Load()\n df85Pass(t,s,opt)\n if ma2383Prices.Load()!=beforeStable{t.Fatal("unchanged quiet mark unnecessarily repriced")}','''beforeStable:=s.rotGain
 df85Pass(t,s,opt)
 if s.rotGain!=beforeStable{t.Fatal("unchanged quiet mark did not preserve the same price")}''')
assert 'ma2383Prices' not in s and 'ma2383Refresh' not in s
p.write_text(s.replace('MA2383 prior','MA2390 prior'))
