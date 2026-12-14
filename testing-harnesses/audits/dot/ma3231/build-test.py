from pathlib import Path
import sys
stock,prior,out=map(Path,sys.argv[1:])
s=stock.read_text()
i=s.index("func (s *Store) expireMultipart(")
j=s.index("func (o MaintOptions) encoding()",i)
stock_method=s[i:j].replace("func (s *Store) expireMultipart(","func (s *Store) ma3231StockExpiry(",1)
t=prior.read_text()
t=t.replace("ma3225","ma3231").replace("MA3225","MA3231")
t=t.replace("\tdefer ma3221Group.Store(false)\n","")
t=t.replace("k < 4","k < 3").replace("(j + k) % 4","(j + k) % 3").replace("[]int{1, 4, 16, 1}[arm]","[]int{1, 16, 1}[arm]")
t=t.replace("ma3221Group.Store(width > 1)\n\t\t\t\t\tma3231Width.Store(int32(width))","call:=s.ma3231StockExpiry\n\t\t\t\t\tif width>1{call=s.expireMultipart}")
t=t.replace("ma3221Group.Store(width > 1)\n\t\t\tma3231Width.Store(int32(width))","call:=s.ma3231StockExpiry\n\t\t\tif width>1{call=s.expireMultipart}").replace("[]int{1, 4, 16}","[]int{1, 16}")
t=t.replace("s.expireMultipart(t.Context(), rule, now)","call(t.Context(), rule, now)").replace("s.expireMultipart(ctx, rule, now)","call(ctx, rule, now)")
assert t.count("call := s.ma3231StockExpiry")+t.count("call:=s.ma3231StockExpiry")==2
assert "ma3221" not in t and "ma3231Width" not in t
out.write_text(t+"\n"+stock_method)
