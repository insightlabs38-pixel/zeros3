# MA3220: Signed roster mutation and replay, prototype only

Test-only wiring answers flat listings for one experimental bucket.
After successful local append, actual typed create, abort and complete
feed the capped overlay under Store.mu. Signed same-key marker,
create/abort/complete, cap-overflow rebuild and journal reopen returned
raw stock XML. Part replacement and unrelated bucket writes did not
disturb the view; grouping/prefix use the incumbent route.

A separate signed test warmed an empty view, deleted the bucket,
required NoSuchBucket, and recreated it. The bucket-existence guard
runs under the same lock used to capture the candidate. Both tests
passed normal and race. No new durable state or format.

This prototype must not be adopted: MA3223 confirms that whole-upload
pointers retain abandoned part graphs until rebuild. These receipts
justify the mutation/wire shape only, not pointer cache resource
behavior, production concurrency, or a detached cache default.
