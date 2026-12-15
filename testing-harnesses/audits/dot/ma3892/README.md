# MA3892: compute reconstruction probe bounds once, reuse the window set
The actual packed B5 pin/delta family made the same exact plan and
range estimates in ordinary and race. Augment its measured probe
sequence with repeats, duplicates, missing digests and trimmed rank
coverage to isolate work at a higher probe count (4,160 total).

At 33 planned pieces the combined lookup and bounded window-set
arms reduced 3.84→1.73 ms and 2,126,096→8,528 allocated bytes.
At 16 planned pieces, 3.90→1.72 ms and 2,122,864→6,480 bytes.
Both combined times beat stock in all seven paired rounds. Set
reuse nearly eliminates allocations on its own; lookup reduction
accounts for much of the elapsed gain. Neither keeps a memo after
return, makes fewer real authenticated reads, or changes placement.
MA3910 is the targeted clean qualification with an independent stock
reference and actual rebuild control. Not whole-maintenance timing.
