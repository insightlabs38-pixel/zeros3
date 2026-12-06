# LR128: Can a cheaper seal proof be seen by clients?
Measure the cumulative MA192+MA193 exact read-back changes on real
concurrent local Store operations with bounded background segment rolls.
Use equal fixed paced reads, distinct and shared bodies, variable row
density, small and stock-size segment targets, and a no-roll control.
Check all acknowledged bodies and deep pack integrity after timed I/O.
Separate ext4 scratch from tmpfs; don't characterize main write latency
using a benchmark whose temporary filesystem was assumed.
