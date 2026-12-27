from pathlib import Path
import sys
s=Path(sys.argv[1]).read_text()
a='func (m *authMigrator) planRepGroupsUnion(kinds map[int]repKind, count map[repKind]int) error {'
assert s.count(a)==1
s=s.replace(a,'''// authRepSavingBound preserves the historical truncation in range and saturates
// only when the comparison boundary cannot fit the integer-priced group bytes.
func authRepSavingBound(n int64, saving float64) int64 {
    v:=float64(n)*(1-saving)
    if v >= float64(math.MaxInt64) { return math.MaxInt64 }
    if v <= float64(math.MinInt64) { return math.MinInt64 }
    return int64(v)
}

'''+a)
for a,b in [('int64(float64(bound) * (1 - m.pol.MinSaving))','authRepSavingBound(bound, m.pol.MinSaving)'),('int64(float64(m.groupReclaimable(built, builtCDCRefs)) * (1 - m.pol.MinSaving))','authRepSavingBound(m.groupReclaimable(built, builtCDCRefs), m.pol.MinSaving)')]:
 assert s.count(a)==1;s=s.replace(a,b)
a='func (s *Store) AuthorityMigrateContext(ctx context.Context, pol AuthPolicy) (AuthReport, error) {'
assert s.count(a)==1;s=s.replace(a,a+'''
    if math.IsNaN(pol.MinSaving) || math.IsInf(pol.MinSaving,0) {
      return AuthReport{}, fmt.Errorf("authority: minimum saving must be finite")
    }''')
Path(sys.argv[2]).write_text(s)
