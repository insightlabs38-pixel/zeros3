# MA4928: hold completion-channel changes after real J2 concurrency

The independent normal and race bursts mixed four signed HTTP/2 deletes with four signed PUTs, on real transaction units. Every response and visible/refetched byte matched, and the read-only reopen saw the acknowledged keys and absence of deleted keys. Existing journal/notification points stayed in place. Actual transaction unit counts varied with admission timing; the experiment does not equate changes in average timing with a change in fsync contract.

At 96 keys per delete, channels fell from 396 to 16 for the one-pair arm, or roughly 10 with direct leaders omitted. Ordinary median allocation still rose from 1.858 to 1.883 MB for one pair (0/4 against both stock allocation controls); direct omission fell to 1.805 MB but won only 2/4 in both normal and race. The one-pair ordinary wall median was 2.889→3.437 ms. Race timing was also mixed. The single-key burst did not establish a robust gain.

Do not publish the reserved clean patch. Removing channels is real but isn't a reliable end-to-end win in the concurrent transaction-unit path. No production queue change, early response, or altered fsync.
