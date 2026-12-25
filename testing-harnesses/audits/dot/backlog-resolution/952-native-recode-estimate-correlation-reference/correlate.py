from pathlib import Path
import re
p=Path(__file__).resolve().parent
actual={}
for l in (p/'947-price-analysis.txt').read_text().splitlines()[1:]:
 a=l.split();actual[a[0],a[1]]=a
src947={}
for l in (p/'947-native-panel.txt').read_text().splitlines():
 if 'price947 family=' not in l:continue
 a=dict(re.findall(r'(\w+)=([^ ]+)',l));src947[a['family'],a['live']]=a
print('family live actual_extra_B predicted_B group immediate lower_threshold native_price_over_predicted_days CPU_only_days_if_material')
for l in (p/'panel.txt').read_text().splitlines():
 if 'recode952 family=' not in l:continue
 a=dict(re.findall(r'(\w+)=([^ ]+)',l));x=actual[a['family'],a['live']];v=src947[a['family'],a['live']]
 assert int(a['native_trim_est'])==int(x[2]) and a['records']==v['records'] and a['logical']==v['logical'] and a['source']==v['source']
 pred=float(a['predicted']);price=float(a['price']);actualB=float(x[4]);cpu_days=float(x[-1])*0.015 if actualB>1024 else None
 print(f"{a['family']} {a['live']} {actualB:.0f} {pred:.0f} {a['group']} {a['immediate']} {a['renteligible']} {price/pred:.2f}" if pred else f"{a['family']} {a['live']} {actualB:.0f} 0 {a['group']} {a['immediate']} {a['renteligible']} n/a",f"{cpu_days:.1f}" if cpu_days is not None else "n/a")
