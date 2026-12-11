# MA1269: explain where the one-pass byte saving goes in end-to-end offload

MA1261 verified one source pass but did not establish lower wide-pack
completion time. Keep source accounting and use separate timestamps for
planning/preparation before PUT, upload, HEAD + full readback, and
sidecar/stub publication. Compare the native signed local receiver
without artificial delay and one delayed wide control; retain bundled
and multipart unchanged controls. No production instrumentation or
adoption decision unless the phase evidence is consistent.
