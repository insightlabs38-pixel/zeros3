from pathlib import Path
import subprocess,sys
subprocess.run(['python3','lr735/generate.py',sys.argv[1],sys.argv[2]],check=True)
out=Path(sys.argv[2]);s=out.read_text().replace('func main()','func originalScannerMain()')
a=s.index('func cdcCut('); b=s.index('// cdcScan rolls',a)
for stride in [8,12]:
 name=str(stride)
 x=s[a:b].replace('cdcCut','cdcCut'+name).replace('cdcScan','cdcScan'+name)
 lines=[f'func cdcScan{name}(p []byte, h, mask uint64) (int,uint64) {{',' j:=0',f' for ;j<len(p)-{stride-1};j+={stride}{{']
 for i in range(stride):
  lines.append(f'  g{i}:=gearTable[p[j+{i}]]')
 for i in range(stride):
  if i%4==0:lines.append(f'  t{i}:=g{i}')
  else:lines.append(f'  t{i}:=(t{i-1}<<1)+g{i}')
 for i in range(stride):
  terms=''.join(f'+(t{prior}<<{i-prior})' for prior in range(3,i,4))
  lines.append(f'  h{i}:=(h<<{i+1}){terms}+t{i}')
  lines.append(f'  if h{i}&mask==0{{return j+{i},h{i}}}')
 lines.extend([f'  h=h{stride-1}', ' }',' for ;j<len(p);j++{{ h=(h<<1)+gearTable[p[j]]; if h&mask==0{{return j,h}} }}'.replace('{{','{').replace('}}','}'),' return -1,h','}'])
 s+='\n'+x+'\n'+'\n'.join(lines)+'\n'
out.write_text(s)
