package tests

import (
	"fmt"
	"strings"
)

type SuiteKey struct {
	Module string
	Task   string
}

func (k SuiteKey) Valid() bool {
	return strings.TrimSpace(k.Module) != "" && strings.TrimSpace(k.Task) != ""
}

func (k SuiteKey) TaskPath() string {
	if k.Module == ":" {
		return ":" + k.Task
	}
	return k.Module + ":" + k.Task
}

func (k SuiteKey) String() string {
	return k.Module + ":" + k.Task
}

type Suite struct {
	Key SuiteKey
}

func NewSuite(key SuiteKey) (Suite, error) {
	if !key.Valid() {
		return Suite{}, fmt.Errorf("suite key %s:%s is invalid", key.Module, key.Task)
	}
	return Suite{Key: key}, nil
}
