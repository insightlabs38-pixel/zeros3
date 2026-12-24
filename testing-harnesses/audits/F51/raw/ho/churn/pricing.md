| step | team-a L / S / X / Sh / cur | team-b L / S / X / Sh / cur | team-c L / S / X / Sh / cur | team-d L / S / X / Sh / cur | live / store MiB |
|---|---|---|---|---|---|
| 1-a-and-c | 123.1 / 49.4 / 49.4 / 49.4 / 14.9 | 0.0 / 0.0 / 0.0 / 0.0 / 0.0 | 144.9 / 38.0 / 38.0 / 38.0 / 18.4 | 0.0 / 0.0 / 0.0 / 0.0 / 0.0 | 87.4 / 109.6 |
| 2-b-ingests | 123.1 / 49.4 / 44.8 / 47.1 / 14.9 | 190.9 / 62.1 / 57.5 / 59.8 / 26.5 | 144.9 / 38.0 / 38.0 / 38.0 / 18.4 | 0.0 / 0.0 / 0.0 / 0.0 / 0.0 | 144.9 / 179.0 |
| 3-b-prunes-history | 123.1 / 49.4 / 44.8 / 47.1 / 14.9 | 52.7 / 32.2 / 27.7 / 29.9 / 26.5 | 144.9 / 38.0 / 38.0 / 38.0 / 18.4 | 0.0 / 0.0 / 0.0 / 0.0 / 0.0 | 115.1 / 179.6 |
| 4-b-retires | 123.1 / 49.4 / 49.4 / 49.4 / 14.9 | 0.0 / 0.0 / 0.0 / 0.0 / 0.0 | 144.9 / 38.0 / 38.0 / 38.0 / 18.4 | 0.0 / 0.0 / 0.0 / 0.0 / 0.0 | 87.4 / 180.4 |
| 5-d-mirrors-a | 123.1 / 49.4 / 34.6 / 42.0 / 14.9 | 0.0 / 0.0 / 0.0 / 0.0 / 0.0 | 144.9 / 38.0 / 38.0 / 38.0 / 18.4 | 14.9 / 15.0 / 0.2 / 7.6 / 14.8 | 87.6 / 180.6 |

Charge moved by other owners only (owner absent from the step's actors); |relative change| per method:
  2-b-ingests team-a: logical +0.0%, standalone +0.0%, exclusive -9.3%, amortized -4.7%, scoped-cur +0.0%
  2-b-ingests team-c: logical +0.0%, standalone +0.0%, exclusive +0.0%, amortized +0.0%, scoped-cur +0.0%
  3-b-prunes-history team-a: logical +0.0%, standalone +0.0%, exclusive +0.1%, amortized +0.0%, scoped-cur +0.0%
  3-b-prunes-history team-c: logical +0.0%, standalone +0.0%, exclusive +0.0%, amortized +0.0%, scoped-cur +0.0%
  4-b-retires team-a: logical +0.0%, standalone +0.0%, exclusive +10.2%, amortized +4.9%, scoped-cur +0.0%
  4-b-retires team-c: logical +0.0%, standalone +0.0%, exclusive +0.0%, amortized +0.0%, scoped-cur +0.0%
  5-d-mirrors-a team-a: logical +0.0%, standalone +0.0%, exclusive -30.0%, amortized -15.0%, scoped-cur +0.0%
  5-d-mirrors-a team-c: logical +0.0%, standalone +0.0%, exclusive +0.0%, amortized +0.0%, scoped-cur +0.0%
max |change| by others: logical 0.0%, standalone 0.0%, exclusive 30.0%, amortized 15.0%, scoped-cur 0.0%

Quota decisions flipped by other owners (quota = 1.05x the charge at each possible setting step):
  logical: 0 []
  standalone: 0 []
  exclusive: 4 ['set@2-b-ingests:4-b-retires:team-a->over', 'set@2-b-ingests:5-d-mirrors-a:team-a->under', 'set@3-b-prunes-history:4-b-retires:team-a->over', 'set@3-b-prunes-history:5-d-mirrors-a:team-a->under']
  amortized: 0 []
