# Recovery alias for MA4166

The manifest-derived follow-up tried matching gofmt-normalized text to the
unformatted intermediate script output. It stopped before compilation,
so no Go test result exists to repeat or discard. Format that intermediate
before applying the follow-up, and let the existing serial launcher retry
MA4166 once at the next append checkpoint. The original result path,
phase fingerprints and validation requirements remain unchanged.
