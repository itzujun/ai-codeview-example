// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package svc

import (
	"github.com/itzujun/ai-codeview-example/internal/config"
)

type ServiceContext struct {
	Config config.Config
	Store  *Store
}

func NewServiceContext(c config.Config) *ServiceContext {
	return &ServiceContext{
		Config: c,
		Store:  NewStore(),
	}
}
