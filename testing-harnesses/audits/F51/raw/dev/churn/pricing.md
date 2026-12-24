| step | team-a L / S / X / Sh / cur | team-b L / S / X / Sh / cur | team-c L / S / X / Sh / cur | team-d L / S / X / Sh / cur | live / store MiB |
|---|---|---|---|---|---|
| 1-a-and-c | 46.6 / 14.9 / 14.9 / 14.9 / 4.3 | 0.0 / 0.0 / 0.0 / 0.0 / 0.0 | 31.6 / 15.3 / 15.3 / 15.3 / 4.9 | 0.0 / 0.0 / 0.0 / 0.0 / 0.0 | 30.2 / 33.9 |
| 2-b-ingests | 46.6 / 14.9 / 6.8 / 10.9 / 4.3 | 44.1 / 18.3 / 10.2 / 14.2 / 4.7 | 31.6 / 15.3 / 15.3 / 15.3 / 4.9 | 0.0 / 0.0 / 0.0 / 0.0 / 0.0 | 40.4 / 46.6 |
| 3-b-prunes-history | 46.6 / 14.9 / 13.1 / 14.0 / 4.3 | 9.4 / 6.4 / 4.6 / 5.5 / 4.7 | 31.6 / 15.3 / 15.3 / 15.3 / 4.9 | 0.0 / 0.0 / 0.0 / 0.0 / 0.0 | 34.8 / 46.8 |
| 4-b-retires | 46.6 / 14.9 / 14.9 / 14.9 / 4.3 | 0.0 / 0.0 / 0.0 / 0.0 / 0.0 | 31.6 / 15.3 / 15.3 / 15.3 / 4.9 | 0.0 / 0.0 / 0.0 / 0.0 / 0.0 | 30.2 / 46.9 |
| 5-d-mirrors-a | 46.6 / 14.9 / 10.6 / 12.8 / 4.3 | 0.0 / 0.0 / 0.0 / 0.0 / 0.0 | 31.6 / 15.3 / 15.3 / 15.3 / 4.9 | 4.3 / 4.3 / 0.0 / 2.2 / 4.3 | 30.2 / 47.0 |

Charge moved by other owners only (owner absent from the step's actors); |relative change| per method:
  2-b-ingests team-a: logical +0.0%, standalone +0.0%, exclusive -54.1%, amortized -27.1%, scoped-cur +0.0%
  2-b-ingests team-c: logical +0.0%, standalone +0.0%, exclusive +0.0%, amortized +0.0%, scoped-cur +0.0%
  3-b-prunes-history team-a: logical +0.0%, standalone +0.0%, exclusive +91.4%, amortized +28.8%, scoped-cur +0.0%
  3-b-prunes-history team-c: logical +0.0%, standalone +0.0%, exclusive +0.0%, amortized +0.0%, scoped-cur +0.0%
  4-b-retires team-a: logical +0.0%, standalone +0.0%, exclusive +13.8%, amortized +6.5%, scoped-cur +0.0%
  4-b-retires team-c: logical +0.0%, standalone +0.0%, exclusive +0.0%, amortized +0.0%, scoped-cur +0.0%
  5-d-mirrors-a team-a: logical +0.0%, standalone +0.0%, exclusive -28.8%, amortized -14.4%, scoped-cur +0.0%
  5-d-mirrors-a team-c: logical +0.0%, standalone +0.0%, exclusive +0.0%, amortized +0.0%, scoped-cur +0.0%
max |change| by others: logical 0.0%, standalone 0.0%, exclusive 91.4%, amortized 28.8%, scoped-cur 0.0%

Quota decisions flipped by other owners (quota = 1.05x the charge at each possible setting step):
  logical: 0 []
  standalone: 0 []
  exclusive: 3 ['set@2-b-ingests:3-b-prunes-history:team-a->over', 'set@3-b-prunes-history:4-b-retires:team-a->over', 'set@3-b-prunes-history:5-d-mirrors-a:team-a->under']
  amortized: 3 ['set@2-b-ingests:3-b-prunes-history:team-a->over', 'set@3-b-prunes-history:4-b-retires:team-a->over', 'set@3-b-prunes-history:5-d-mirrors-a:team-a->under']
