package applications

import (
	"fmt"
	"safar/internal/staff"
	"testing"
)

func TestTransitionMatrix(t *testing.T) {
	m := map[string][]staff.Role{"accepted>additional_documents_requested": {staff.System, staff.Manager, staff.Admin},
		"draft>documents_required": {staff.Applicant, staff.System, staff.Manager, staff.Admin}, "draft>ready": {staff.Applicant, staff.Manager, staff.Admin},
		"documents_required>ready": {staff.Applicant, staff.Manager, staff.Admin}, "ready>review": {staff.Applicant, staff.Manager, staff.Admin},
		"review>documents_required": {staff.System, staff.Manager, staff.Admin}, "ready>documents_required": {staff.System, staff.Manager, staff.Admin},
		"review>submitted": {staff.Manager, staff.Admin}, "submitted>additional_documents_requested": {staff.System, staff.Manager, staff.Admin},
		"submitted>accepted": {staff.Manager, staff.Admin}, "submitted>rejected": {staff.Manager, staff.Admin},
		"additional_documents_requested>review": {staff.Applicant, staff.Manager, staff.Admin}, "accepted>enrolled": {staff.Manager, staff.Admin},
	}
	states := []Status{Draft, DocumentsRequired, Ready, Review, Submitted, Additional, Accepted, Rejected, Enrolled, Withdrawn, "unknown"}
	for _, from := range []Status{Draft, DocumentsRequired, Ready, Review, Submitted, Additional, Accepted} {
		m[string(from)+">withdrawn"] = []staff.Role{staff.Applicant, staff.Manager, staff.Admin}
	}
	for _, from := range states {
		for _, to := range states {
			for _, role := range []staff.Role{staff.Applicant, staff.System, staff.Manager, staff.Specialist, staff.Admin, "unknown"} {
				t.Run(fmt.Sprintf("%s/%s/%s", from, to, role), func(t *testing.T) {
					want := false
					for _, r := range m[string(from)+">"+string(to)] {
						want = want || r == role
					}
					if Allowed(from, to, role) != want {
						t.Fatalf("unexpected transition result; want %v", want)
					}
				})
			}
		}
	}
}
func TestComputedTimeline(t *testing.T) {
	cases := []struct {
		name       string
		complete   bool
		docs       []string
		status     Status
		key, state string
	}{{"new", false, nil, Draft, "profile", "in_progress"}, {"needs files", true, nil, Draft, "documents", "in_progress"}, {"correction", true, []string{"needs_correction"}, Submitted, "documents", "needs_attention"}, {"translation", true, []string{"uploaded"}, Draft, "translation", "in_progress"}, {"review", true, []string{"translated"}, Draft, "review", "in_progress"}, {"certification", true, []string{"approved"}, Review, "certification", "in_progress"}, {"submitted", true, []string{"certified"}, Submitted, "decision", "in_progress"}, {"enrolled", true, []string{"certified"}, Enrolled, "decision", "completed"}}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			stages := Timeline(c.complete, c.docs, c.status)
			if len(stages) != 7 {
				t.Fatal("expected 7 computed stages")
			}
			for _, s := range stages {
				if s.Key == c.key && s.State != c.state {
					t.Fatalf("%s=%s want %s", s.Key, s.State, c.state)
				}
			}
		})
	}
}
