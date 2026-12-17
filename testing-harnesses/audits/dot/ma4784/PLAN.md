# MA4784: test bounded Retry-After on signed idempotent requests

Independent local DF123/124 experiment based on LR1158. Validate
delta and HTTP-date forms, malformed/ambiguous hints and bounded
deadlines. One real one-second minimum-delay control each in the
buffered and streaming client; preserve terminal response bodies
when honoring a minimum would exceed budget. Reject excessive
hints rather than sleep indefinitely or retry before them. No
additional attempts and no commit replay. Existing no-hint jitter
continues. No provider load or default policy selection here;
the cap is a test assumption, not inferred production pricing.
