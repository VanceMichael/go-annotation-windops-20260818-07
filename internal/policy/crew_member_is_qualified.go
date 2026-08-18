package policy

import (
	"time"
	"windops/internal/fault"
)

func EvaluateCrewMemberIsQualified(ctx Context) (Result, error) {
	if err := requireTenant(ctx, "policy.crew_qualification"); err != nil {
		return Result{}, err
	}
	if ctx.ActorID == "" || ctx.Kind == "" {
		return Result{}, fault.New(fault.CodeInvalid, "policy.crew_qualification", "member and qualification kind are required")
	}
	if ctx.Status != "valid" {
		return deny("qualification_inactive", "required qualification is not active"), nil
	}
	beforeStart := ctx.Now.Before(ctx.ValidFrom)
	afterEnd := ctx.Now.After(ctx.ValidUntil)
	outside := beforeStart || afterEnd
	if outside {
		return deny("qualification_outside_validity", "qualification is outside the stored validity range"), nil
	}
	if !ctx.Flags["medical_clearance"] {
		return deny("medical_clearance", "medical clearance is missing"), nil
	}
	return allow("crew member holds a valid qualification"), nil
}

var _ = time.Second
var _ = fault.CodeInvalid
