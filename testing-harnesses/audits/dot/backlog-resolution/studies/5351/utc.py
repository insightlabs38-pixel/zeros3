import pathlib,datetime as dt,bisect,json,hashlib,math
from fractions import Fraction
import erfa
out=pathlib.Path(__file__).parent/'out';raw=(out/'leap-second.dat').read_bytes()
epoch=dt.date(1972,1,1);DAY=86400000000;S=1000000;asof=dt.date(2027,1,1)
effective=[];offset=[]
for line in raw.decode().splitlines():
 if not line.strip()or line.startswith('#'):continue
 mjd,d,m,y,off=line.split();date=dt.date(int(y),int(m),int(d));assert int(float(mjd))==(date-dt.date(1858,11,17)).days
 effective.append(date);offset.append(int(off))
assert effective[0]==epoch and offset[0]==10 and len(effective)==28 and offset[-1]==37
assert 'File expires on 28 June 2027' in raw.decode()
expiry=dt.date(2027,6,28);coverage=min(expiry,asof)
def nominal(date):return (date-epoch).days*DAY
def transitions(eff,off):return [nominal(d)+(t-10)*S for d,t in zip(eff,off)]
def utc_to_tick(date,h,m,s,micro,eff=effective,off=offset):
 if date<epoch or date>=coverage or not(0<=h<24 and 0<=m<60 and 0<=micro<S):raise ValueError('UTC coverage')
 i=bisect.bisect_right(eff,date)-1
 if i<0:raise ValueError('UTC epoch')
 step=off[i+1]-off[i] if i+1<len(eff) and eff[i+1]==date+dt.timedelta(days=1) else 0
 if s==60:
  if (h,m)!=(23,59) or step!=1:raise ValueError('invalid leap')
  return nominal(date)+DAY+(off[i]-10)*S+micro
 if not 0<=s<60 or step==-1 and (h,m,s)==(23,59,59):raise ValueError('invalid second')
 return nominal(date)+(h*3600+m*60+s)*S+micro+(off[i]-10)*S
def tick_to_utc(tick,eff=effective,off=offset):
 trans=transitions(eff,off);i=bisect.bisect_right(trans,tick)-1
 if i<0:raise ValueError('UTC epoch')
 if i+1<len(trans)and off[i+1]-off[i]==1 and tick>=trans[i+1]-S:
  date=eff[i+1]-dt.timedelta(days=1);assert date<coverage
  return(date,23,59,60,tick-(trans[i+1]-S))
 us=tick-(off[i]-10)*S;day,r=divmod(us,DAY);date=epoch+dt.timedelta(days=day)
 if date>=coverage:raise ValueError('UTC coverage')
 h,r=divmod(r,3600*S);m,r=divmod(r,60*S);s,micro=divmod(r,S)
 return(date,h,m,s,micro)
def tai(tick):
 # Same instant TAI nominal civil scale starts 1972-01-01 00:00:10.
 days,rem=divmod(tick+10*S,DAY);date=epoch+dt.timedelta(days=days);h,rem=divmod(rem,3600*S);m,rem=divmod(rem,60*S);s,micro=divmod(rem,S);return(date,h,m,s,micro)
def arr(x):
 d,h,m,s,us=x;return[d.year,d.month,d.day,h,m,s,us]
vals=[]
for i,date in enumerate(effective[1:],1):
 boundary=transitions(effective,offset)[i]
 for delta in (-2*S,-S,-S+1,-S+S//2,-1,0,1,S,2*S,DAY):
  tick=boundary+delta;u=tick_to_utc(tick);assert utc_to_tick(*u)==tick
  y,m,d,h,mi,sec,us=arr(u)
  # SOFA-derived ERFA independent calendar/time-scale transforms, exact microsecond format.
  a,b=erfa.dtf2d('UTC',y,m,d,h,mi,sec+us/1e6);ta,tb=erfa.utctai(a,b)
  yy,mm,dd,hms=erfa.d2dtf('TAI',6,ta,tb);eh,emi,es,eus=[int(hms[x])for x in ('h','m','s','f')]
  expected=[int(yy),int(mm),int(dd),eh,emi,es,eus];got=arr(tai(tick));assert got==expected,(u,got,expected)
  ua,ub=erfa.taiutc(ta,tb);yy,mm,dd,hms=erfa.d2dtf('UTC',6,ua,ub);back=[int(yy),int(mm),int(dd)]+[int(hms[x])for x in ('h','m','s','f')];assert back==arr(u),(u,back)
  vals.append({'effective':str(date),'delta_us':delta,'tick_us':tick,'utc':arr(u),'tai':got})
# CF published example seconds since 2016-12-31 23:59:58: coordinate4 -> 2017-01-01 00:00:01 UTC.
t0=utc_to_tick(dt.date(2016,12,31),23,59,58,0)
assert arr(tick_to_utc(t0+4*S))==[2017,1,1,0,0,1,0]
# Distinct legacy standard gives coordinate3 for same civil label, not a physical seconds statement.
bad=[(dt.date(1971,12,31),23,59,59,0),(dt.date(2016,12,30),23,59,60,0),(dt.date(2016,12,31),12,0,60,0),(dt.date(2027,1,1),0,0,0,0)]
for u in bad:
 try:utc_to_tick(*u);raise AssertionError('bad instant accepted')
 except ValueError:pass
# Controlled hypothetical negative leap, separate from real IERS table.
eff=effective+[dt.date(2020,1,1)];off=offset+[36];b=transitions(eff,off)[-1]
assert arr(tick_to_utc(b-S,eff,off))==[2019,12,31,23,59,58,0]
assert arr(tick_to_utc(b,eff,off))==[2020,1,1,0,0,0,0]
try:utc_to_tick(dt.date(2019,12,31),23,59,59,0,eff,off);raise AssertionError('negative leap removed second admitted')
except ValueError:pass
(out/'utc-oracle.json').write_text(json.dumps({'table_sha256':hashlib.sha256(raw).hexdigest(),'expiry':str(expiry),'asof_exclusive':str(asof),'erfa':erfa.__version__,'authority_cases':vals,'negative_leap_control':'only synthetic; removed 23:59:59 and contiguous tick verified','invalid_refusals':len(bad)},indent=2)+'\n')
print('actual authority boundary cases',len(vals),'ERFA version',erfa.__version__,'all exact', 'negative leap and coverage controls pass')
