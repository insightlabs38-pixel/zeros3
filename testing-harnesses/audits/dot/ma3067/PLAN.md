# MA3067 · Combine only independently certified DF94 follow-ups

MA3065 proved the preview hunks could apply and invert together. This
stage waits for standalone certificates for MA3049, MA3057, MA3060,
MA3063 and MA3064. Recover MA3046 and the standalones from the pinned
DF94 owner, apply only semantic changes, verify exact inverse before
gofmt, and restamp once. A combined test run must cover signed
reachability/diff, snapshot/bundle restore, dictionary/residual
codec controls and both Linux builds. MA3055 may be applied to
the validation test checkout, never to the production patch.
