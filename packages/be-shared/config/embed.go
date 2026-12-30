package config

import _ "embed"

//go:embed policies.go.yml
var DefaultRolePoliciesYAML []byte
