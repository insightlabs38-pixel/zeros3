//go:build df48lab && df48base

package main

import "context"

// df48LabReuse: the incumbent engine has no memo.
func df48LabReuse(o *MaintOptions) {}

// df48LifeExplicit: the incumbent's kick path is the same pass.
func df48LifeExplicit(r *maintRunner, t interface{ Context() context.Context }) { r.pass(t.Context()) }
