package tests

import "strings"

type Type string

const (
	TypeUnit        Type = "unit"
	TypeIntegration Type = "integration"
	TypeViewModel   Type = "viewmodel"
)

func Types() []Type {
	return []Type{TypeUnit, TypeIntegration, TypeViewModel}
}

func ParseType(value string) (Type, bool) {
	testType := Type(value)
	return testType, testType.Valid()
}

func (t Type) Valid() bool {
	switch t {
	case TypeUnit, TypeIntegration, TypeViewModel:
		return true
	default:
		return false
	}
}

func Classify(className string) (Type, bool) {
	name := className
	if index := strings.LastIndexByte(name, '.'); index >= 0 {
		name = name[index+1:]
	}
	switch {
	case strings.HasSuffix(name, "IntegrationTest"):
		return TypeIntegration, true
	case strings.HasSuffix(name, "ViewModelTest"):
		return TypeViewModel, true
	case strings.HasSuffix(name, "Test"):
		return TypeUnit, true
	default:
		return "", false
	}
}

type SuiteKey struct {
	Module string
	Task   string
	Type   Type
}

func (k SuiteKey) Valid() bool {
	return strings.TrimSpace(k.Module) != "" && strings.TrimSpace(k.Task) != "" && k.Type.Valid()
}

func (k SuiteKey) TaskPath() string {
	if k.Module == ":" {
		return ":" + k.Task
	}
	return k.Module + ":" + k.Task
}

func (k SuiteKey) String() string {
	return k.Module + ":" + k.Task + ":" + string(k.Type)
}

type Suite struct {
	Key     SuiteKey
	Classes []string
}

func (s Suite) clone() Suite {
	s.Classes = append([]string(nil), s.Classes...)
	return s
}
