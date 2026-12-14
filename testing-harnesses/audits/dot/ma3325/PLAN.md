# MA3325: Size the existing temporary signed block by decoded bytes

The protocol packer still uses exactly 1 MiB frames, plus the
same tail and terminator. A request containing less than one
frame cannot need a full 1 MiB temporary block. The header
guarantees decoded is nonzero for any constructed batch.
Qualify short, minus one, exact, plus one, multiframe and
remainder lengths by inspecting emitted loopback data. The
wire fixture checks frame extent, body and total length; the
unchanged DF99 signed server fixtures authenticate actual
success, partition, lost-reply and partial commits.

Hold pooled spool buffers independently. Their savings were
smaller and no concurrent shared-pool contention proof exists.
