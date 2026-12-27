# Result: matched original-order pages explain window gain; grouping is conditional
18 exact source/mode/size arms, same exact query receipts as 2375. Corrected pass makes global header identical and independently reparses the actual selected page records for category selection; original pass preserved.

At 64KiB target, mixed grouping vs same-size original-order pages:
- Django directory: 1.262x storage, 2.980x eight-row input, 0.501x category input.
- Django extension: 1.078x storage, 2.325x eight-row input, 0.330x category input.
- Django operation: 1.003x storage, 1.025x eight-row input, 0.741x category input.
- Django commit: 1.024x storage, 1.077x eight-row input, 0.993x category input.
- Actual node exporter: 1.011x storage, 1.125x eight-row input, 0.927x category input (second fixture almost identical).

Thus the earlier window improvement against 1MiB ordinary blocks was primarily finer framing rather than reordering. Strong selective category results on Django directories/extensions remain, but original temporal locality is lost and storage increases. Mixed framing remains conditional and should never default just because a comparison with coarse pages looks favorable. Cold input metric includes full represented compressed routing metadata but no physical bytes, CPU or remote latency claim.
