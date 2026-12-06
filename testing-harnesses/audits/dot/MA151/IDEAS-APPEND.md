- Verify reuse retains the largest read buffer seen in one command (at
  most 1 MiB), instead of reallocating a reader per pack. It does not
  eliminate the peak buffer. Check sorted vs mixed pack sizes and RSS
  before generalizing to concurrent callers.
- An independent block-local proof can eliminate the full decoded record
  scratch on just the large DEFLATE lane. File checks still require a
  fully verified staged pack. Existing callback/damage reporting needs the
  ordinary decoder. Consider promotion only if it pays over reader reuse
  in true remote-to-local recall, including mixed codec batches.
- Avoid replacing the durable full proof with upstream object metadata
  or a digest observed on different bytes. Copy/verification may be
  pipelined only if commit/rename still waits for intact local bytes.
