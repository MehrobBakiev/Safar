package staff

type Role string

const (
	Applicant  Role = "applicant"
	Manager    Role = "manager"
	Specialist Role = "doc_specialist"
	Admin      Role = "admin"
	System     Role = "system"
)

type Actor struct {
	ID   string `json:"id"`
	Role Role   `json:"role"`
	IP   string `json:"-"`
}

var permissions = map[Role]map[string]bool{
	Manager:    {"dashboard": true, "accounts": true, "applications": true, "comments": true, "tasks": true, "support": true},
	Specialist: {"dashboard": true, "accounts": true, "documents": true, "comments": true, "tasks": true},
	Admin:      {"dashboard": true, "accounts": true, "applications": true, "documents": true, "comments": true, "tasks": true, "support": true, "audit": true, "catalog": true, "billing": true, "notifications": true, "deletions": true},
}

func Can(role Role, permission string) bool { return permissions[role][permission] }
