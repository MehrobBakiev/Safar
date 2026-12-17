package documents

import (
	"fmt"
	"safar/internal/staff"
)

type Status string

const (
	Checking        Status = "checking"
	Uploaded        Status = "uploaded"
	Translating     Status = "translating"
	Translated      Status = "translated"
	InReview        Status = "in_review"
	NeedsCorrection Status = "needs_correction"
	Approved        Status = "approved"
	Certified       Status = "certified"
)

type Rule struct {
	From, To Status
	Roles    []staff.Role
}

var Rules = []Rule{
	{Checking, Uploaded, []staff.Role{staff.System}}, {Checking, NeedsCorrection, []staff.Role{staff.System}},
	{Uploaded, Translating, []staff.Role{staff.Applicant}}, {Translating, Translated, []staff.Role{staff.System}},
	{Translating, NeedsCorrection, []staff.Role{staff.System}}, {Translated, Translating, []staff.Role{staff.Applicant}},
	{Translated, InReview, []staff.Role{staff.Applicant}}, {Uploaded, InReview, []staff.Role{staff.Applicant}},
	{InReview, Approved, []staff.Role{staff.Specialist, staff.Admin}}, {InReview, NeedsCorrection, []staff.Role{staff.Specialist, staff.Admin}},
	{Approved, NeedsCorrection, []staff.Role{staff.Specialist, staff.Admin}}, {Approved, Certified, []staff.Role{staff.Specialist, staff.Admin}},
	{NeedsCorrection, Checking, []staff.Role{staff.Applicant}},
}

type TransitionError struct {
	From, To Status
	Role     staff.Role
}

func (e *TransitionError) Error() string {
	return fmt.Sprintf("document_transition:%s:%s:%s", e.From, e.To, e.Role)
}
func Allowed(from, to Status, role staff.Role) bool {
	for _, r := range Rules {
		if r.From == from && r.To == to {
			for _, v := range r.Roles {
				if v == role {
					return true
				}
			}
		}
	}
	return false
}
