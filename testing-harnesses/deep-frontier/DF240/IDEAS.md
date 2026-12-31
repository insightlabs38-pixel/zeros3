# DF240 ideas (beyond the mission)

- A cooperative pace point inside the LZRC coder (every few hundred KiB of input) would let a lent worker stop within milliseconds when S3 requests
  begin, instead of at the end of its block; loans could then be made beside steady S3 traffic that leaves cores idle. It needs a way to hand the rest of a
  block back, since the ordered emitter waits for it.
- A request-class signal for native requests (`/_zeros3/`): tree batches, volume writes and NBD are foreground too, and long polls (change feeds) are not.
