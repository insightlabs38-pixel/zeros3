# MA4256: bounded pad reserve cuts actual direct-parser CPU and bytes

On the two exact wide fixture recipes, the isolated direct parser
drops allocated bytes per parse from 5.16→2.92 MB and 5.74→3.51 MB.
Process CPU medians fall 4.56→3.10 ms and 4.92→3.66 ms. Allocation,
CPU and elapsed each improve in all eight rotated pairs on each
fixture. Parsed values and canonical inputs are identical. These
numbers are for fresh parse work, not S3 or end-to-end query latency.

Each recipe contains 3,072 explicit pad slices and about 292k pad
values. All measured slices fit the conservative reserve, the largest
162 entries. The remainder is an opportunity for **scoped** parsing,
while the format and all error checks remain the same. [MA4266](../ma4266/PLAN.md) tests validation without allocation outside a
requested page; zero, invalid and whole ranges retain eager behavior.
The clean artifact and independent full/race validation are MA4244.
