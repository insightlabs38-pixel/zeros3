from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a="// planRepGroupsUnion admits a kind's group by union accounting, constructing"
assert s.count(a)==1
s=s.replace(a,'''// authRepSavingBound preserves the historical truncation in range and saturates
// only when the comparison boundary cannot fit the integer-priced group bytes.
func authRepSavingBound(n int64, saving float64) int64 {
\tv := float64(n) * (1 - saving)
\tif v >= float64(math.MaxInt64) {
\t\treturn math.MaxInt64
\t}
\tif v <= float64(math.MinInt64) {
\t\treturn math.MinInt64
\t}
\treturn int64(v)
}

'''+a)
for a,b in [('int64(float64(bound) * (1 - m.pol.MinSaving))','authRepSavingBound(bound, m.pol.MinSaving)'),('int64(float64(m.groupReclaimable(built, builtCDCRefs)) * (1 - m.pol.MinSaving))','authRepSavingBound(m.groupReclaimable(built, builtCDCRefs), m.pol.MinSaving)')]:
 assert s.count(a)==1;s=s.replace(a,b)
a='''func (s *Store) AuthorityMigrateContext(ctx context.Context, pol AuthPolicy) (AuthReport, error) {
\tif err := ctx.Err(); err != nil {
\t\treturn AuthReport{}, err
\t}'''
assert s.count(a)==1;s=s.replace(a,a+'''
\tif math.IsNaN(pol.MinSaving) || math.IsInf(pol.MinSaving, 0) {
\t\treturn AuthReport{}, fmt.Errorf("authority: minimum saving must be finite")
\t}''')
Path(sys.argv[2]).write_text(s)
