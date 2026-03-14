package auth

import (
	"fmt"

	"github.com/casbin/casbin/v2"
)

// CasbinEnforcer реализует ports.Authorizer через casbin.
type CasbinEnforcer struct {
	enforcer *casbin.Enforcer
}

// NewCasbinEnforcer создаёт CasbinEnforcer из model и policy файлов.
func NewCasbinEnforcer(modelPath, policyPath string) (*CasbinEnforcer, error) {
	e, err := casbin.NewEnforcer(modelPath, policyPath)
	if err != nil {
		return nil, fmt.Errorf("casbin new enforcer: %w", err)
	}
	return &CasbinEnforcer{enforcer: e}, nil
}

func (c *CasbinEnforcer) Enforce(role, resource, action string) (bool, error) {
	return c.enforcer.Enforce(role, resource, action)
}

func (c *CasbinEnforcer) AddPolicy(role, resource, action string) (bool, error) {
	return c.enforcer.AddPolicy(role, resource, action)
}

func (c *CasbinEnforcer) RemovePolicy(role, resource, action string) (bool, error) {
	return c.enforcer.RemovePolicy(role, resource, action)
}
