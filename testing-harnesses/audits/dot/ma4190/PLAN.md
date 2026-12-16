# MA4190: pristine Parquet trailer isolation with exact threshold controls

Select only the minimal 8-byte trailer trick from MA4176 if its
signed/native controls agree ordinary/race. Restrict it further: only
split a real footer whose body remains larger than the inline threshold.
Keep the original behavior for small footers and all other frames so a
boundary-near file never pulls an otherwise-external body into the root.
Existing Frame/FrameComp readers prove and reconstruct identically; no
wire or S3 semantics changes. Two wide DuckDB signed controls, inline
threshold±8 tests, 1 fresh producer stamp, Linux amd64/arm64 and exact
inverse. This is an independently reusable patch on audit/dot only,
not an integration or production default change.
