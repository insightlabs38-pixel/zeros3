from pathlib import Path
r=Path(__file__).resolve().parent
p=r/'src'/'zeros3.go'
s=p.read_text()
a=s.index('func lzrcDecode(')
b=s.index('\n// ---- range encoder',a)
# Adjacent section comments are harmless; compile only the complete decoder.
stock=s[a:b]
stock=stock[:stock.rindex('\n}')+2]
needle='\t\t\t\tfor sym < 0x100 {\n'
first=stock.index(needle)
start=stock.index(needle,first+len(needle))
tail=stock.index('\n\t\t\t\t}\n\t\t\t}',start)
body=stock[start+len(needle):tail]
variants=[]
for n in (2,4,8):
 repeated='\n'.join('\t\t\t\t\t{\n'+body+'\n\t\t\t\t\t}' for _ in range(n))
 loop=f'\t\t\t\tfor bits:=0;bits<8;bits+={n} {{\n'+repeated
 if n==8:
  loop='\t\t\t\t{\n'+repeated
 changed=stock[:start]+loop+stock[tail:]
 variants.append(changed.replace('func lzrcDecode(',f'func ma1565Decode{n}(',1))
trace=stock.replace('func lzrcDecode(', 'func ma1565TraceDecode(',1).replace('m *lzrcModel) error','m *lzrcModel, stats *[3]int) error',1)
q='			var prev uint32'
assert trace.count(q)==1
trace=trace.replace(q,'			if state < 7 { stats[0]++ } else { stats[1]++ }\n'+q)
q='		var n uint32'
assert trace.count(q)==1
trace=trace.replace(q,'		stats[2]++\n'+q)
variants.append(trace)
(r/'src'/'ma1565_generated.go').write_text('package main\n\n'+'\n\n'.join(variants)+'\n')
