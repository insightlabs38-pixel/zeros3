from pathlib import Path
import subprocess,sys
a,b=map(Path,sys.argv[1:]);r=Path(__file__).resolve().parents[1]
subprocess.run([sys.executable,str(r/'ma3528/generate.py'),str(a),str(b)],check=True)
s=b.read_text()
i=s.index('var ma3528ExpiryWidth atomic.Int32')
j=s.index('func (s *Store) ma3528ExpireGroups',i)
k=s.index('func (s *Store) expireMultipart',j)
n=s.index('\nfunc (o MaintOptions) encoding()',k)
v=s[j:k];x='func (s *Store) ma3528ExpireGroups(ctx context.Context, rule *multipartExpiryRule, now time.Time, width int) (int,error) {'
assert v.count(x)==1
v=v.replace(x,'''// expireMultipart rechecks captured candidates before each durable group.
func (s *Store) expireMultipart(ctx context.Context, rule *multipartExpiryRule, now time.Time) (int, error) {
	const width = multipartExpiryCommitGroup''')
b.write_text(s[:i]+'const multipartExpiryCommitGroup = 16\n\n'+v+s[n:])
