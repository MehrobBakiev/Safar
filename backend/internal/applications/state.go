package applications

import (
	"fmt"
	"safar/internal/staff"
)

type Status string

const (
	Draft             Status = "draft"
	DocumentsRequired Status = "documents_required"
	Ready             Status = "ready"
	Review            Status = "review"
	Submitted         Status = "submitted"
	Additional        Status = "additional_documents_requested"
	Accepted          Status = "accepted"
	Rejected          Status = "rejected"
	Enrolled          Status = "enrolled"
	Withdrawn         Status = "withdrawn"
)

type Rule struct {
	From, To Status
	Roles    []staff.Role
}

var Rules = []Rule{{Accepted, Additional, []staff.Role{staff.System, staff.Manager, staff.Admin}},
	{Draft, DocumentsRequired, []staff.Role{staff.Applicant, staff.System, staff.Manager, staff.Admin}},
	{Draft, Ready, []staff.Role{staff.Applicant, staff.Manager, staff.Admin}},
	{DocumentsRequired, Ready, []staff.Role{staff.Applicant, staff.Manager, staff.Admin}},
	{Ready, Review, []staff.Role{staff.Applicant, staff.Manager, staff.Admin}},
	{Review, DocumentsRequired, []staff.Role{staff.System, staff.Manager, staff.Admin}},
	{Ready, DocumentsRequired, []staff.Role{staff.System, staff.Manager, staff.Admin}},
	{Review, Submitted, []staff.Role{staff.Manager, staff.Admin}},
	{Submitted, Additional, []staff.Role{staff.System, staff.Manager, staff.Admin}},
	{Submitted, Accepted, []staff.Role{staff.Manager, staff.Admin}},
	{Submitted, Rejected, []staff.Role{staff.Manager, staff.Admin}},
	{Additional, Review, []staff.Role{staff.Applicant, staff.Manager, staff.Admin}},
	{Accepted, Enrolled, []staff.Role{staff.Manager, staff.Admin}},
}

type TransitionError struct {
	From, To Status
	Role     staff.Role
}

func (e *TransitionError) Error() string {
	return fmt.Sprintf("application_transition:%s:%s:%s", e.From, e.To, e.Role)
}
func Allowed(from, to Status, role staff.Role) bool {
	if from == "unknown" || from == "" {
		return false
	}
	if to == Withdrawn && from != Enrolled && from != Rejected && from != Withdrawn {
		return role == staff.Applicant || role == staff.Manager || role == staff.Admin
	}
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
