package documents

import (
	"fmt"
	"safar/internal/staff"
	"testing"
)

func TestTransitionMatrix(t *testing.T) {
	expected := map[string][]staff.Role{
		"checking>uploaded": {staff.System}, "checking>needs_correction": {staff.System},
		"uploaded>translating": {staff.Applicant}, "uploaded>in_review": {staff.Applicant},
		"translating>translated": {staff.System}, "translating>needs_correction": {staff.System},
		"translated>translating": {staff.Applicant}, "translated>in_review": {staff.Applicant},
		"in_review>approved": {staff.Specialist, staff.Admin}, "in_review>needs_correction": {staff.Specialist, staff.Admin},
		"approved>needs_correction": {staff.Specialist, staff.Admin}, "approved>certified": {staff.Specialist, staff.Admin},
		"needs_correction>checking": {staff.Applicant},
	}
	states := []Status{Checking, Uploaded, Translating, Translated, InReview, NeedsCorrection, Approved, Certified, "unknown"}
	roles := []staff.Role{staff.Applicant, staff.System, staff.Manager, staff.Specialist, staff.Admin, "unknown"}
	for _, from := range states {
		for _, to := range states {
			for _, role := range roles {
				t.Run(fmt.Sprintf("%s/%s/%s", from, to, role), func(t *testing.T) {
					want := false
					for _, r := range expected[string(from)+">"+string(to)] {
						want = want || r == role
					}
					if got := Allowed(from, to, role); got != want {
						t.Fatalf("Allowed=%v want %v", got, want)
					}
				})
			}
		}
	}
}
