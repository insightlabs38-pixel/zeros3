//go:build df48lab && !df48base

package main

import (
	"context"
	"os"
)

// df48LabReuse marks lab passes as scheduled (memo reuse) when ZEROS3_DF48_REUSE=1.
func df48LabReuse(o *MaintOptions) { o.reuse = os.Getenv("ZEROS3_DF48_REUSE") == "1" }

// df48LifeExplicit runs the runner's explicit (kick) pass.
func df48LifeExplicit(r *maintRunner, t interface{ Context() context.Context }) { r.passWith(t.Context(), false) }
