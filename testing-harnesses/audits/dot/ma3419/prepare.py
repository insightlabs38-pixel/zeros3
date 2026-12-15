from pathlib import Path
r=Path(__file__).resolve().parents[1]
s=(r/'ma3405/ma3405_test.go').read_text().replace('MA3405','MA3419')
s=s.replace('ma3405NotifyLimit','rootFollowerCompletePrefix')
line='    ma3405EarlyNotify.Store(case_.early);defer ma3405EarlyNotify.Store(false)\n'
assert s.count(line)==1
s=s.replace(line,'').replace('{{false,"none"},{true,"none"},{true,"error"},{true,"panic"}}','{{true,"none"},{true,"error"},{true,"panic"}}')
assert 'ma3405' not in s and '{false,"none"}' not in s
(r/'ma3419/ma3419_test.go').write_text(s)
