# MA4930: paired exact scan measurements

Printed medians are process totals on this fixture. Each win beats both
rotating controls for the same round. The table is not a production SLA.

| Lane | Condition | Arm | Writes median | Payload bytes median | Allocated MB | Live delta MB | Process CPU ms | Wall ms | Wins (allocation / CPU / wall) |
|---|---:|---|---:|---:|---:|---:|---:|---:|---|
| owner-focus | 1 | stock controls | n/a | n/a | 0.056 | n/a | 0.051 | 0.048 | controls |
| owner-focus | 1 | per-entry typed | n/a | n/a | 0.056 | n/a | 0.049 | 0.046 | 0/5 / 2/5 / 2/5 |
| owner-focus | 1 | pointer-loop typed | n/a | n/a | 0.056 | n/a | 0.052 | 0.049 | 0/5 / 0/5 / 0/5 |
| owner-focus | 1 | stack-loop typed | n/a | n/a | 0.056 | n/a | 0.048 | 0.046 | 0/5 / 2/5 / 4/5 |
| owner-focus | 1 | pointer-loop totals | n/a | n/a | 0.055 | n/a | 0.057 | 0.053 | 5/5 / 1/5 / 1/5 |
| owner-focus | 1 | stack-loop totals | n/a | n/a | 0.035 | n/a | 0.053 | 0.051 | 5/5 / 2/5 / 2/5 |
| owner-focus | 64 | stock controls | n/a | n/a | 2.707 | n/a | 1.810 | 1.804 | controls |
| owner-focus | 64 | per-entry typed | n/a | n/a | 2.707 | n/a | 1.595 | 1.541 | 0/5 / 2/5 / 3/5 |
| owner-focus | 64 | pointer-loop typed | n/a | n/a | 2.707 | n/a | 1.555 | 1.547 | 0/5 / 2/5 / 2/5 |
| owner-focus | 64 | stack-loop typed | n/a | n/a | 2.707 | n/a | 1.767 | 1.694 | 0/5 / 1/5 / 1/5 |
| owner-focus | 64 | pointer-loop totals | n/a | n/a | 1.352 | n/a | 1.356 | 1.248 | 5/5 / 5/5 / 5/5 |
| owner-focus | 64 | stack-loop totals | n/a | n/a | 1.331 | n/a | 1.276 | 1.270 | 5/5 / 3/5 / 3/5 |
| owner-focus | 4,096 | stock controls | n/a | n/a | 8.176 | n/a | 14.450 | 10.552 | controls |
| owner-focus | 4,096 | per-entry typed | n/a | n/a | 8.176 | n/a | 11.745 | 8.174 | 0/5 / 2/5 / 2/5 |
| owner-focus | 4,096 | pointer-loop typed | n/a | n/a | 8.176 | n/a | 11.712 | 8.178 | 0/5 / 1/5 / 1/5 |
| owner-focus | 4,096 | stack-loop typed | n/a | n/a | 8.176 | n/a | 12.719 | 8.679 | 0/5 / 2/5 / 2/5 |
| owner-focus | 4,096 | pointer-loop totals | n/a | n/a | 4.048 | n/a | 8.417 | 5.971 | 5/5 / 4/5 / 5/5 |
| owner-focus | 4,096 | stack-loop totals | n/a | n/a | 4.047 | n/a | 8.040 | 6.241 | 5/5 / 4/5 / 5/5 |
| owner-race | 1 | stock controls | n/a | n/a | 0.056 | n/a | 0.445 | 0.438 | controls |
| owner-race | 1 | per-entry typed | n/a | n/a | 0.056 | n/a | 0.513 | 0.461 | 0/5 / 0/5 / 0/5 |
| owner-race | 1 | pointer-loop typed | n/a | n/a | 0.056 | n/a | 0.430 | 0.423 | 0/5 / 1/5 / 2/5 |
| owner-race | 1 | stack-loop typed | n/a | n/a | 0.056 | n/a | 0.545 | 0.516 | 0/5 / 0/5 / 0/5 |
| owner-race | 1 | pointer-loop totals | n/a | n/a | 0.055 | n/a | 0.525 | 0.516 | 5/5 / 1/5 / 1/5 |
| owner-race | 1 | stack-loop totals | n/a | n/a | 0.035 | n/a | 0.412 | 0.405 | 5/5 / 3/5 / 3/5 |
| owner-race | 64 | stock controls | n/a | n/a | 2.707 | n/a | 19.835 | 19.695 | controls |
| owner-race | 64 | per-entry typed | n/a | n/a | 2.707 | n/a | 18.677 | 18.572 | 0/5 / 3/5 / 3/5 |
| owner-race | 64 | pointer-loop typed | n/a | n/a | 2.707 | n/a | 18.745 | 18.651 | 0/5 / 2/5 / 2/5 |
| owner-race | 64 | stack-loop typed | n/a | n/a | 2.707 | n/a | 17.401 | 17.299 | 0/5 / 4/5 / 4/5 |
| owner-race | 64 | pointer-loop totals | n/a | n/a | 1.352 | n/a | 18.364 | 18.224 | 5/5 / 4/5 / 4/5 |
| owner-race | 64 | stack-loop totals | n/a | n/a | 1.331 | n/a | 18.648 | 18.073 | 5/5 / 3/5 / 3/5 |
| owner-race | 4,096 | stock controls | n/a | n/a | 8.176 | n/a | 75.838 | 68.838 | controls |
| owner-race | 4,096 | per-entry typed | n/a | n/a | 8.176 | n/a | 72.582 | 66.458 | 0/5 / 2/5 / 2/5 |
| owner-race | 4,096 | pointer-loop typed | n/a | n/a | 8.176 | n/a | 72.433 | 65.106 | 0/5 / 2/5 / 2/5 |
| owner-race | 4,096 | stack-loop typed | n/a | n/a | 8.176 | n/a | 71.017 | 63.254 | 0/5 / 3/5 / 3/5 |
| owner-race | 4,096 | pointer-loop totals | n/a | n/a | 4.048 | n/a | 66.682 | 62.593 | 5/5 / 4/5 / 4/5 |
| owner-race | 4,096 | stack-loop totals | n/a | n/a | 4.047 | n/a | 63.614 | 59.981 | 5/5 / 4/5 / 4/5 |
