package policyyaml

import (
	"fmt"
	"strings"

	"evals.local/shared/config"
	"evals.local/shared/core/domain"
	"gopkg.in/yaml.v3"
)

// YAMLPolicyLoader ports safetrack's RolePolicyLoader.java into Go.
type YAMLPolicyLoader struct {
	allPolicies []domain.RolePolicy
	byRoleKey   map[string][]domain.PolicyStatement
}

func NewDefaultLoader() (*YAMLPolicyLoader, error) {
	return NewFromYAML(config.DefaultRolePoliciesYAML)
}

func NewFromYAML(raw []byte) (*YAMLPolicyLoader, error) {
	var pf domain.PolicyFile
	if err := yaml.Unmarshal(raw, &pf); err != nil {
		return nil, fmt.Errorf("parse role-policies.yml: %w", err)
	}
	byRole := make(map[string][]domain.PolicyStatement, len(pf.Policies))
	for _, p := range pf.Policies {
		roleKey := policyNameToRoleKey(p.PolicyName)
		byRole[roleKey] = p.PolicyDocument.Statement
	}
	return &YAMLPolicyLoader{
		allPolicies: pf.Policies,
		byRoleKey:   byRole,
	}, nil
}

func (l *YAMLPolicyLoader) StatementsForOrgRole(role domain.OrgRole) []domain.PolicyStatement {
	return l.byRoleKey[string(role)]
}

func (l *YAMLPolicyLoader) StatementsForGlobalRole(role domain.GlobalRole) []domain.PolicyStatement {
	if role == domain.GlobalRoleSuperAdmin {
		return l.byRoleKey[string(domain.GlobalRoleSuperAdmin)]
	}
	return nil
}

func (l *YAMLPolicyLoader) AllPolicies() []domain.RolePolicy {
	return l.allPolicies
}

// policyNameToRoleKey converts "ClientManagerPolicy" -> "CLIENT_MANAGER", "OrgAdminPolicy" -> "ORG_ADMIN", etc.
func policyNameToRoleKey(policyName string) string {
	trimmed := strings.TrimSuffix(policyName, "Policy")
	var out strings.Builder
	for i, r := range trimmed {
		if i > 0 && r >= 'A' && r <= 'Z' {
			prev := rune(trimmed[i-1])
			if prev >= 'a' && prev <= 'z' {
				out.WriteByte('_')
			}
		}
		out.WriteRune(r)
	}
	return strings.ToUpper(out.String())
}
