import re,statistics,pathlib,json
text=(pathlib.Path(__file__).parent/'out/panel.txt').read_text();p=re.findall(r'selected=(\d+) closure=(\d+) samples=(\d+) cpu_ns=(\d+) wall=[^ ]+ actual logical=(\d+) calls=(\d+)',text);rows=[tuple(map(int,x)) for x in p];assert len(rows)==66
def triple(v):return [min(v),statistics.median(v),max(v)]
out=dict(panel_groups=len(rows),selected_calls=sum(x[2] for x in rows),logical_over_selected=triple([x[4]/x[2]/x[0] for x in rows]),cpu_ms_per_read=triple([x[3]/x[2]/1e6 for x in rows]),component_calls_per_read=triple([x[5]/x[2] for x in rows]));print(json.dumps(out,indent=2))
