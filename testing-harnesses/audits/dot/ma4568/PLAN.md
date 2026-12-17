# MA4568: bounded directory walk before a restored image is published
Restore's final syncTree fsyncs directories only but materializes and
sorts the entire roster of each directory, including files. Stream
entry batches and sort only child directories; preserve sync order,
error handling and final destination-parent sync. Compare exact order
and normal/race allocation on physically populated directories. This
isolates the final local durability walk from the DF119 copy-buffer fix.
