# MA3516: exact lazy multipart counts; cold cost visible
Both native lanes passed real create/complete/abort, V4 checkpoint
reopen, and shrinking the derived counts back to nil. A cold
nonempty refusal did not build the index; live counts matched the
authoritative upload map. No persisted field or change in denial.

With 65,536 synthetic foreign uploads, the first signed negative
with index construction took 15.29 ms. Once warm, median 3.26 ms
stock to 0.16 ms indexed, favorable 10/10, and scanned visits
65,536 to zero. One cold sample is not a break-even estimate;
MA3520 independently varies size and bucket cardinality, more
cold samples, and actual durable create/abort overhead.
No eager or normal default recommendation.
