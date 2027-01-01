import pathlib,json,hashlib,re,math,warnings,netCDF4 as nc,cftime,numpy as np
from fractions import Fraction
base=pathlib.Path(__file__).parent;out=base/'out';root=pathlib.Path('/tmp/zs-time5348');root.mkdir(exist_ok=True)
DAY=86400000000
aliases={'gregorian':'standard','365_day':'noleap','366_day':'all_leap'}
def calname(s):return aliases.get(s.lower(),s.lower())
def astro(y,cal):
 if cal in ('standard','julian'):
  if y==0:raise ValueError('year-zero')
  return y+1 if y<0 else y
 return y
def civil(y,cal):return y-1 if y<=0 and cal in ('standard','julian') else y
def leap(y,cal):
 if cal=='all_leap':return True
 if cal in ('noleap','360_day'):return False
 if cal=='julian':return y%4==0
 return y%4==0 and (y%100!=0 or y%400==0)
def mlen(y,m,cal):
 if cal=='360_day':return 30
 return [31,28+int(leap(y,cal)),31,30,31,30,31,31,30,31,30,31][m-1]
def jdn(y,m,d,jul):
 a=(14-m)//12;yy=y+4800-a;mm=m+12*a-3
 return d+(153*mm+2)//5+365*yy+yy//4-(0 if jul else yy//100)+(0 if jul else yy//400)-(32083 if jul else 32045)
def forward(year,m,d,cal):
 y=astro(year,cal)
 actual='proleptic_gregorian' if cal=='tai' else cal
 if cal=='tai' and (year,m,d)<(1958,1,1):raise ValueError('TAI epoch')
 if cal=='standard':
  if (year,m,d)>=(1582,10,15):actual='proleptic_gregorian'
  elif (year,m,d)<=(1582,10,4):actual='julian'
  else:raise ValueError('cutover gap')
 if m<1 or m>12 or d<1 or d>mlen(y,m,actual):raise ValueError('date')
 if actual in ('360_day','noleap','all_leap'):
  n={'360_day':360,'noleap':365,'all_leap':366}[actual];return y*n+sum(mlen(y,i,actual)for i in range(1,m))+d-1
 if actual not in ('julian','proleptic_gregorian'):raise ValueError('calendar')
 return jdn(y,m,d,actual=='julian')
def reverse(n,cal):
 actual=('proleptic_gregorian' if n>=2299161 else 'julian') if cal=='standard' else ('proleptic_gregorian' if cal=='tai' else cal)
 if cal=='tai' and n<jdn(1958,1,1,False):raise ValueError('TAI epoch')
 if actual in ('360_day','noleap','all_leap'):
  year,day=divmod(n,{'360_day':360,'noleap':365,'all_leap':366}[actual]);m=1
  while day>=mlen(year,m,actual):day-=mlen(year,m,actual);m+=1
  return civil(year,cal),m,day+1
 # Binary search Gregorian/Julian astronomical year; valid for negative ordinals.
 lo,hi=-10000000,10000000
 while lo+1<hi:
  y=(lo+hi)//2
  if jdn(y,1,1,actual=='julian')<=n:lo=y
  else:hi=y
 y=lo;day=n-jdn(y,1,1,actual=='julian');m=1
 while day>=mlen(y,m,actual):day-=mlen(y,m,actual);m+=1
 return civil(y,cal),m,day+1
pattern=re.compile(r'^\s*([a-zA-Z_]+)\s+since\s+([+-]?\d+)-(\d{1,2})-(\d{1,2})(?:[ T](\d{1,2})(?::(\d{1,2})(?::(\d+(?:\.\d*)?))?)?)?\s*(Z|[+-]\d{1,2}(?::?\d{2})?)?\s*$',re.I)
def convert(x,units,cal):
 cal=calname(cal)
 if cal not in ('standard','julian','proleptic_gregorian','noleap','all_leap','360_day','tai'):raise ValueError('unsupported calendar')
 m=pattern.fullmatch(units)
 if not m:raise ValueError('units')
 u,y,mo,d,h,mi,s,tz=m.groups();u=u.lower().rstrip('s')
 factor={'day':DAY,'hour':3600000000,'minute':60000000,'second':1000000,'millisecond':1000,'microsecond':1}.get(u)
 if u=='month' and cal=='360_day':factor=30*DAY
 if u=='common_year' and cal=='noleap':factor=365*DAY
 if factor is None:raise ValueError('unit')
 h,mi=int(h or 0),int(mi or 0);sec=Fraction(s or '0')
 if h>=24 or mi>=60 or sec>=60:raise ValueError('reference time')
 offset=0
 if tz and tz.upper()!='Z':
  sign=1 if tz[0]=='+' else -1;z=tz[1:]
  if ':' in z:a,b=map(int,z.split(':'))
  elif len(z)>2:a,b=int(z[:-2]),int(z[-2:])
  else:a,b=int(z),0
  if a>23 or b>59:raise ValueError('timezone')
  offset=sign*(a*60+b)*60000000
 if cal=='tai' and offset!=0:raise ValueError('TAI timezone')
 day=forward(int(y),int(mo),int(d),cal)
 # Model exact binary float input plus exact reference microsecond sum.
 us=round(Fraction(x)*factor+day*DAY+h*3600000000+mi*60000000+sec*1000000-offset)
 dd,us=divmod(us,DAY);yy,mm,ddate=reverse(dd,cal)
 hh,us=divmod(us,3600000000);minute,us=divmod(us,60000000);second,micro=divmod(us,1000000)
 return [yy,mm,ddate,hh,minute,second,micro]
p=root/'calendar-controls.nc';controlled=[
 ('mixed','standard','days since 1582-10-04 00:00:00',[0,1,2,-1,-2,.5,1.5]),
 ('julian','julian','days since 1900-02-28',[0,1,2,-1,.25,10,100]),
 ('proleptic','proleptic_gregorian','days since 1900-02-28',[0,1,2,-1,.25,10,100]),
 ('noleap','noleap','days since 2000-02-28',[0,1,2,-1,.25,365,-365]),
 ('allleap','all_leap','days since 1900-02-28',[0,1,2,-1,.25,366,-366]),
 ('day360','360_day','days since 2000-02-30',[0,1,2,-1,.25,360,-360]),
 ('month360','360_day','months since 2000-01-01',[0,1,-1,.5,-.5,12,-12]),
 ('commonyear','365_day','common_years since 2000-01-01',[0,1,-1,.5,-.5,12,-12]),
 ('timezone','standard','hours since 1964-03-12 12:09:00 -9:00',[0,1,-1,1.25,-1.25,.001,-.001]),
 ('fraction','proleptic_gregorian','seconds since 1970-01-01 00:00:00.123456',[0,.5,-.5,.000001,-.000001,60,-60]),
 ('yearzero','360_day','days since 0000-01-01',[0,1,-1,360,-360,.5,-.5]),
 ('bce_legacy','julian','days since -0001-12-30',[0,1,2,-1,-2,.5,-.5]),
 ('utc_held','utc','seconds since 2016-12-31 23:59:58',[0,1,2,3,4,-1,86400]),
 ('tai_held','tai','seconds since 2000-01-01',[0,1,2,3,4,-1,86400]),
 ('tai_boundary','tai','seconds since 1958-01-01',[0,1,2,3,4,-1,86400]),
 ('tai_bad_tz','tai','seconds since 2000-01-01 00:00:00 +01:00',[0,1,2,3,4,-1,86400]),
]
with nc.Dataset(p,'w',format='NETCDF3_64BIT_DATA')as d:
 d.createDimension('n',7)
 for name,cal,u,values in controlled:
  v=d.createVariable(name,'f8',('n',));v.units=u;v.calendar=cal;v[:]=np.array(values,np.float64)
rows=[]
for p in sorted(pathlib.Path('/tmp/zs-netcdf5292-originals').glob('*.nc'))+[p]:
 with nc.Dataset(p)as d:
  for name,v in d.variables.items():
   if not hasattr(v,'units') or ' since ' not in str(v.units):continue
   v.set_auto_maskandscale(False);a=np.asarray(v[...]).reshape(-1);cal=getattr(v,'calendar','standard');units=v.units
   idx=np.arange(len(a)) # all actual values in these files, including real 2920 weather times
   values=[]
   for i in idx:
    value=float(a[i]);r={'index':int(i),'raw_bits':np.asarray(a[i]).astype(a.dtype.newbyteorder('>')).tobytes().hex()}
    if not math.isfinite(value):r['model_error']='nonfinite';r['library_error']='nonfinite';values.append(r);continue
    try:r['model']=convert(value,units,cal)
    except Exception as e:r['model_error']=str(e)
    try:
     with warnings.catch_warnings():
      warnings.simplefilter('ignore');x=cftime.num2date(value,units,calendar=cal,only_use_cftime_datetimes=True)
     r['library']=[x.year,x.month,x.day,x.hour,x.minute,x.second,x.microsecond]
    except Exception as e:r['library_error']=str(e)
    values.append(r)
   exact=sum(x.get('model')==x.get('library') and 'model'in x for x in values)
   rows.append({'file':p.name,'var':name,'dtype':a.dtype.str,'units':units,'calendar':cal,'values':values,'exact':exact})
   print(p.name,name,cal,len(values),exact,flush=True)
(out/'time-oracle.json').write_text(json.dumps(rows,separators=(',',':'))+'\n')
(out/'producer.json').write_text(json.dumps({'file':'calendar-controls.nc','sha256':hashlib.sha256(p.read_bytes()).hexdigest(),'bytes':p.stat().st_size},indent=2)+'\n')
