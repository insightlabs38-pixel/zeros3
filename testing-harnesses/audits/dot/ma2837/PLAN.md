# MA2837: measure physical bytes and real reads of the 40-byte raw layout

MA2836's raw-only row looked good in a cached-buffer kernel. Test it
on a fully written synced **lab file**, preserving the existing body
prefix and representing precisely the same verified index rows. Write
the stock control the same way. The alternate marker/footer deliberately
cannot be opened as a ZeroS3 pack. Do not touch any input pack.

Measure actual allocated file blocks and warm local ReadAt timings
for both row access and payload access. Every sampled payload must
prove its complete digest; check the reconstructed index and the
unaltered pack body bytes. Use one real archive chunk pack and one
larger native small-object fixture; alternate stock/control arms.
This is not signed serving, remote reads, or a format adoption.
