# MA4866: qualify the exact header for buffered v1 object descriptions
One pristine owner, one producer stamp. Only successful v1 object
describe replies with already serialized JSON of 64 KiB through
the existing peer buffer ceiling get an explicit Content-Length.
Keep negotiation, snapshots, all other helpers and small replies
unchanged. No storage/format/auth/retry change.

Require the physical MA4860 holdout, signed HTTP/1 and HTTP/2 exact
typed bodies around the chosen threshold, existing short-body retry
and maximum-bound sentinel, DF124/DF59 and snapshot route negatives,
focused retire-all, race, both Linux builds and exact forward/inverse.
This is an allocation carry, not a blanket response or latency claim.
