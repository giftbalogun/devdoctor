package app

import (
	"fmt"

	"github.com/giftbalogun/devdoctor/internal/checks/website"
	"github.com/giftbalogun/devdoctor/pkg/checks"
)

type Factory func(target string, runtime checks.Runtime) checks.Checker

type Registry struct {
	factories map[string]Factory
}

func NewRegistry() Registry {
	return Registry{factories: map[string]Factory{
		"website": func(target string, runtime checks.Runtime) checks.Checker {
			return website.New(target, runtime)
		},
	}}
}

func (r Registry) Create(name, target string, runtime checks.Runtime) (checks.Checker, error) {
	factory, ok := r.factories[name]
	if !ok {
		return nil, fmt.Errorf("%s checker is registered in the roadmap but not enabled in this build", name)
	}
	return factory(target, runtime), nil
}
