# MA4608: reject oversized lab batch rows before materializing the file
The signed prototype has bounded replies, but its legacy source path
can first materialize a large file and then point-fetch it again.
Test a file-backed admission check on its open descriptor before
the batch read: retain legal existing digest proofs and fallback
outcomes, compare exact request counts and bytes read by the batch
source. Packed-backed rows are deliberately left to the existing
point route in this isolated prototype, not a production policy.
