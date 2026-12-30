import pathlib,sys,difflib,re
p=pathlib.Path(sys.argv[1]);old=p.read_text();s=old
i=s.index('type LASPointIndexLimits struct');j=s.index('func lasPointCoordinates',i)
part=s[i:j]
part,n=re.subn(r'(GroupBytes\s+int64)',r'\1; OccupancyBytes int64',part,count=1);assert n==1
part,n=re.subn(r'(groups\s+\[\]lasPointGroup\s*;?)',r'\1\n occupancy [][8]uint64;',part,count=1);assert n==1
s=s[:i]+part+s[j:]
i=s.index('func(s *Store) FileTreeOpenLASPointIndex') if 'func(s *Store) FileTreeOpenLASPointIndex' in s else s.index('func (s *Store) FileTreeOpenLASPointIndex')
j=s.index('func(v *LASPointIndex) Geometry') if 'func(v *LASPointIndex) Geometry' in s else s.index('func (v *LASPointIndex) Geometry')
part=s[i:j]
# Add explicit cap check and occupancy installation after private group slice allocation.
part,n=re.subn(r'l.GroupRows\s*<\s*0',r'l.GroupRows<0||l.OccupancyBytes< -1',part,count=1);assert n==1
anchor=r'(v\s*=\s*&LASPointIndex\{[^\n]*\})'
part,n=re.subn(anchor,r'\1\n occBudget:=l.OccupancyBytes;if occBudget==0&&groupRows>=1024{occBudget=1<<20};if occBudget>0&&n>0&&n<=uint64(occBudget/64){v.occupancy=make([][8]uint64,0,int(n))}',part,count=1);assert n==1
part,n=re.subn(r'(v.groups\s*=\s*append\(v.groups,\s*g\))',r'\1\n if v.occupancy!=nil{bits,e:=lasPointOccupancy4229(ctx,p,q.PointBytes,g);if e!=nil{return nil,e};v.occupancy=append(v.occupancy,bits)}',part,count=1);assert n==1
s=s[:i]+part+s[j:]
i=s.index('func(v *LASPointIndex) QueryRawBox') if 'func(v *LASPointIndex) QueryRawBox' in s else s.index('func (v *LASPointIndex) QueryRawBox')
j=s.index('func(v *LASPointIndex) Close') if 'func(v *LASPointIndex) Close' in s else s.index('func (v *LASPointIndex) Close')
part=s[i:j]
part,n=re.subn(r'for\s+_,\s*g\s*:=\s*range\s+v.groups',r'for gi,g:=range v.groups',part);assert n==2
part,n=re.subn(r'lasPointGroupOverlap\(g,\s*box\)',r'v.lasPointGroupOverlap4229(gi,g,box)',part);assert n==2
s=s[:i]+part+s[j:]
s+='\n'+pathlib.Path(__file__).with_name('implementation.go.txt').read_text().strip()+'\n'
pathlib.Path(__file__).with_name(sys.argv[2] if len(sys.argv)>2 else 'native.patch').write_text(''.join(difflib.unified_diff(old.splitlines(True),s.splitlines(True),fromfile='a/zeros3.go',tofile='b/zeros3.go')))
