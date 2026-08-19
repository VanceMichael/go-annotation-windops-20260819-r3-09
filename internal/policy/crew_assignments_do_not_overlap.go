package policy

import (
	"time"
	"windops/internal/fault"
)

func EvaluateCrewAssignmentsDoNotOverlap(ctx Context) (Result, error) {
	if err := requireTenant(ctx, "policy.crew_overlap"); err != nil {
		return Result{}, err
	}
	if len(ctx.ExistingStarts) != len(ctx.ExistingEnds) || len(ctx.ExistingStarts) != len(ctx.ExistingIDs) {
		return Result{}, fault.New(fault.CodeInvalid, "policy.crew_overlap", "assignment vectors must align")
	}
	if !ctx.StartsAt.Before(ctx.EndsAt) {
		return Result{}, fault.New(fault.CodeInvalid, "policy.crew_overlap", "candidate assignment must be increasing")
	}
	conflicts := make([]string, 0)
	for i := range ctx.ExistingIDs {
		existingStart, existingEnd := ctx.ExistingStarts[i], ctx.ExistingEnds[i]
		if !existingStart.Before(existingEnd) {
			continue
		}
		overlapStart, overlapEnd := ctx.StartsAt, ctx.EndsAt
		if existingStart.After(overlapStart) {
			overlapStart = existingStart
		}
		if existingEnd.Before(overlapEnd) {
			overlapEnd = existingEnd
		}
		if overlapStart.Before(overlapEnd) {
			conflicts = append(conflicts, ctx.ExistingIDs[i])
		}
	}
	if len(conflicts) > 0 {
		result := deny("crew_double_booked", "crew member already has an overlapping assignment")
		result.IDs = conflicts
		return result, nil
	}
	return allow("crew assignment does not overlap"), nil
}

var _ = time.Second
var _ = fault.CodeInvalid
