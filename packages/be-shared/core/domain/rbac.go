package domain

import "time"

type Effect string

const (
	EffectAllow Effect = "Allow"
	EffectDeny  Effect = "Deny"
)

type PolicyStatement struct {
	Sid      string   `json:"sid" yaml:"Sid"`
	Effect   Effect   `json:"effect" yaml:"Effect"`
	Actions  []string `json:"actions" yaml:"Action"`
	Resource string   `json:"resource" yaml:"Resource"`
}

type PolicyDocument struct {
	Statement []PolicyStatement `json:"statement" yaml:"Statement"`
}

type RolePolicy struct {
	PolicyName     string         `json:"policyName" yaml:"PolicyName"`
	PolicyDocument PolicyDocument `json:"policyDocument" yaml:"PolicyDocument"`
}

type PolicyFile struct {
	Version  string       `json:"version" yaml:"Version"`
	Policies []RolePolicy `json:"policies" yaml:"Policies"`
}

type UserPermissionOverride struct {
	ID        string    `json:"id"`
	UserID    string    `json:"userId"`
	OrgID     string    `json:"orgId"` // empty string = global override
	Action    string    `json:"action"`
	Effect    Effect    `json:"effect"`
	CreatedAt time.Time `json:"createdAt"`
}

type PermissionCatalogItem struct {
	Action      string `json:"action"`
	Description string `json:"description"`
	Category    string `json:"category"`
}

// Canonical RBAC Action constants (ported & adapted from safetrack).
const (
	ActionOrgRead              = "eval:org:read"
	ActionOrgManage            = "eval:org:manage"
	ActionOrgDelete            = "eval:org:delete"
	ActionTeamRead             = "eval:team:read"
	ActionTeamManage           = "eval:team:manage"
	ActionRBACRead             = "eval:rbac:read"
	ActionRBACManage           = "eval:rbac:manage"
	ActionModelRead            = "eval:model:read"
	ActionModelManage          = "eval:model:manage"
	ActionSectorRead           = "eval:sector:read"
	ActionSectorManage         = "eval:sector:manage"
	ActionRuleRead             = "eval:rule:read"
	ActionRuleManageBase       = "eval:rule:manageBase"
	ActionClientRead           = "eval:client:read"
	ActionClientCreate         = "eval:client:create"
	ActionClientUpdate         = "eval:client:update"
	ActionClientDelete         = "eval:client:delete"
	ActionContractRead         = "eval:contract:read"
	ActionContractManage       = "eval:contract:manage"
	ActionProcurementRead      = "eval:procurement:read"
	ActionProcurementCreate    = "eval:procurement:create"
	ActionProcurementUpdate    = "eval:procurement:update"
	ActionProcurementDelete    = "eval:procurement:delete"
	ActionCompanyRead          = "eval:company:read"
	ActionCompanyCreate        = "eval:company:create"
	ActionCompanyUpdate        = "eval:company:update"
	ActionCompanyAdvanceStage  = "eval:company:advanceStage"
	ActionEvaluationRead       = "eval:evaluation:read"
	ActionEvaluationRun        = "eval:evaluation:run"
	ActionNoteRead             = "eval:note:read"
	ActionNoteCreate           = "eval:note:create"
	ActionNoteDelete           = "eval:note:delete"
	ActionMeetingRead          = "eval:meeting:read"
	ActionMeetingManage        = "eval:meeting:manage"
	ActionFileRead             = "eval:file:read"
	ActionFileUpload           = "eval:file:upload"
	ActionFileDelete           = "eval:file:delete"
	ActionShareRead            = "eval:share:read"
	ActionShareManage          = "eval:share:manage"
	ActionRoleAssignSuperAdmin = "eval:role:assignSuperAdmin"
	ActionSystemConfig         = "eval:system:config"
)

func DefaultPermissionCatalog() []PermissionCatalogItem {
	return []PermissionCatalogItem{
		{Action: ActionOrgRead, Description: "Read organization profile and members", Category: "Organization"},
		{Action: ActionOrgManage, Description: "Invite members, manage org settings and SSO domains", Category: "Organization"},
		{Action: ActionOrgDelete, Description: "Delete organization", Category: "Organization"},
		{Action: ActionTeamRead, Description: "Read organization teams and memberships", Category: "Teams"},
		{Action: ActionTeamManage, Description: "Create, update, and assign members to teams", Category: "Teams"},
		{Action: ActionRBACRead, Description: "Inspect role policies and user permission overrides", Category: "RBAC"},
		{Action: ActionRBACManage, Description: "Grant or revoke user Allow/Deny permission overrides", Category: "RBAC"},
		{Action: ActionModelRead, Description: "View configured AI models and slot defaults", Category: "AI Models"},
		{Action: ActionModelManage, Description: "Add, test, reorder, and assign AI models", Category: "AI Models"},
		{Action: ActionSectorRead, Description: "View sectors and sector evaluation parameters", Category: "Sectors & Rules"},
		{Action: ActionSectorManage, Description: "Create and edit sectors and sector evaluation parameters", Category: "Sectors & Rules"},
		{Action: ActionRuleRead, Description: "View base evaluation rules and team blueprints", Category: "Sectors & Rules"},
		{Action: ActionRuleManageBase, Description: "Edit organization-wide base rules and team blueprints", Category: "Sectors & Rules"},
		{Action: ActionClientRead, Description: "View permitted clients", Category: "Clients & Contracts"},
		{Action: ActionClientCreate, Description: "Onboard new clients", Category: "Clients & Contracts"},
		{Action: ActionClientUpdate, Description: "Update client profiles and team/user assignments", Category: "Clients & Contracts"},
		{Action: ActionClientDelete, Description: "Delete clients", Category: "Clients & Contracts"},
		{Action: ActionContractRead, Description: "View client contracts and plans", Category: "Clients & Contracts"},
		{Action: ActionContractManage, Description: "Create and update client contracts and plans", Category: "Clients & Contracts"},
		{Action: ActionProcurementRead, Description: "View procurement engagements", Category: "Procurements"},
		{Action: ActionProcurementCreate, Description: "Create procurement projects for clients", Category: "Procurements"},
		{Action: ActionProcurementUpdate, Description: "Update procurement expectations, rules, and status", Category: "Procurements"},
		{Action: ActionProcurementDelete, Description: "Delete procurement projects", Category: "Procurements"},
		{Action: ActionCompanyRead, Description: "View candidate companies in a procurement", Category: "Companies"},
		{Action: ActionCompanyCreate, Description: "Add candidate companies to evaluate", Category: "Companies"},
		{Action: ActionCompanyUpdate, Description: "Edit candidate company profiles", Category: "Companies"},
		{Action: ActionCompanyAdvanceStage, Description: "Advance or update company procurement stage and eligibility", Category: "Companies"},
		{Action: ActionEvaluationRead, Description: "View AI team evaluation runs, agent transcripts, and scores", Category: "AI Evaluations"},
		{Action: ActionEvaluationRun, Description: "Queue AI team evaluation runs for companies", Category: "AI Evaluations"},
		{Action: ActionNoteRead, Description: "Read progress notes on candidate companies", Category: "Collaboration"},
		{Action: ActionNoteCreate, Description: "Create progress notes and attach documentation", Category: "Collaboration"},
		{Action: ActionNoteDelete, Description: "Delete progress notes", Category: "Collaboration"},
		{Action: ActionMeetingRead, Description: "View scheduled procurement meetings", Category: "Collaboration"},
		{Action: ActionMeetingManage, Description: "Schedule, update, or cancel procurement meetings", Category: "Collaboration"},
		{Action: ActionFileRead, Description: "Download and preview procurement files", Category: "Files & Sharing"},
		{Action: ActionFileUpload, Description: "Upload procurement and company documentation", Category: "Files & Sharing"},
		{Action: ActionFileDelete, Description: "Delete procurement files", Category: "Files & Sharing"},
		{Action: ActionShareRead, Description: "View password-protected client share links", Category: "Files & Sharing"},
		{Action: ActionShareManage, Description: "Create, update, or revoke client share links", Category: "Files & Sharing"},
	}
}
