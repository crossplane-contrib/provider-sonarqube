/*
Copyright 2026 The Crossplane Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package fake

import (
	"context"
	"errors"
	"net/http"

	"github.com/boxboxjason/sonarqube-client-go/v2/sonar"

	"github.com/crossplane/provider-sonarqube/internal/clients/instance"
)

// errNotImplemented indicates function is not implemented.
var errNotImplemented = errors.New("mock function not implemented")

// MockQualityGatesClient is a mock implementation of the
// QualityGatesClient interface.
type MockQualityGatesClient struct {
	CreateFn          func(opt *sonar.QualitygatesCreateOptions) (v *sonar.QualitygatesCreate, resp *http.Response, err error)
	CreateConditionFn func(opt *sonar.QualitygatesCreateConditionOptions) (v *sonar.QualitygatesCreateCondition, resp *http.Response, err error)
	DeleteConditionFn func(opt *sonar.QualitygatesDeleteConditionOptions) (resp *http.Response, err error)
	DeleteFn          func(opt *sonar.QualitygatesDeleteOptions) (resp *http.Response, err error)
	GetByProjectFn    func(opt *sonar.QualitygatesGetByProjectOptions) (v *sonar.QualitygatesGetByProject, resp *http.Response, err error)
	AssignFn          func(opt *sonar.QualitygatesAssignOptions) (resp *http.Response, err error)
	SetDefaultFn      func(opt *sonar.QualitygatesSetDefaultOptions) (resp *http.Response, err error)
	ShowFn            func(opt *sonar.QualitygatesShowOptions) (v *sonar.QualitygatesShow, resp *http.Response, err error)
	UpdateConditionFn func(opt *sonar.QualitygatesUpdateConditionOptions) (resp *http.Response, err error)

	SetAiCodeAssuranceFn func(opt *sonar.QualitygatesSetAiCodeAssuranceOptions) (resp *http.Response, err error)
}

// Ensure MockQualityGatesClient implements QualityGatesClient.
var _ instance.QualityGatesClient = &MockQualityGatesClient{}

// Create implements QualityGatesClient.Create.
func (m *MockQualityGatesClient) Create(_ context.Context, opt *sonar.QualitygatesCreateOptions) (v *sonar.QualitygatesCreate, resp *http.Response, err error) {
	if m.CreateFn != nil {
		return m.CreateFn(opt)
	}

	return nil, nil, errNotImplemented
}

// CreateCondition implements QualityGatesClient.CreateCondition.
func (m *MockQualityGatesClient) CreateCondition(_ context.Context, opt *sonar.QualitygatesCreateConditionOptions) (v *sonar.QualitygatesCreateCondition, resp *http.Response, err error) {
	if m.CreateConditionFn != nil {
		return m.CreateConditionFn(opt)
	}

	return nil, nil, errNotImplemented
}

// DeleteCondition implements QualityGatesClient.DeleteCondition.
func (m *MockQualityGatesClient) DeleteCondition(_ context.Context, opt *sonar.QualitygatesDeleteConditionOptions) (resp *http.Response, err error) {
	if m.DeleteConditionFn != nil {
		return m.DeleteConditionFn(opt)
	}

	return nil, errNotImplemented
}

// Delete implements QualityGatesClient.Delete.
func (m *MockQualityGatesClient) Delete(_ context.Context, opt *sonar.QualitygatesDeleteOptions) (resp *http.Response, err error) {
	if m.DeleteFn != nil {
		return m.DeleteFn(opt)
	}

	return nil, errNotImplemented
}

// GetByProject implements QualityGatesClient.GetByProject.
func (m *MockQualityGatesClient) GetByProject(_ context.Context, opt *sonar.QualitygatesGetByProjectOptions) (v *sonar.QualitygatesGetByProject, resp *http.Response, err error) {
	if m.GetByProjectFn != nil {
		return m.GetByProjectFn(opt)
	}

	return nil, nil, errNotImplemented
}

// Assign implements QualityGatesClient.Assign.
func (m *MockQualityGatesClient) Assign(_ context.Context, opt *sonar.QualitygatesAssignOptions) (resp *http.Response, err error) {
	if m.AssignFn != nil {
		return m.AssignFn(opt)
	}

	return nil, errNotImplemented
}

// SetDefault implements QualityGatesClient.SetDefault.
func (m *MockQualityGatesClient) SetDefault(_ context.Context, opt *sonar.QualitygatesSetDefaultOptions) (resp *http.Response, err error) {
	if m.SetDefaultFn != nil {
		return m.SetDefaultFn(opt)
	}

	return nil, errNotImplemented
}

// SetAiCodeAssurance implements QualityGatesClient.SetAiCodeAssurance.
func (m *MockQualityGatesClient) SetAiCodeAssurance(_ context.Context, opt *sonar.QualitygatesSetAiCodeAssuranceOptions) (resp *http.Response, err error) {
	if m.SetAiCodeAssuranceFn != nil {
		return m.SetAiCodeAssuranceFn(opt)
	}

	return nil, errNotImplemented
}

// Show implements QualityGatesClient.Show.
func (m *MockQualityGatesClient) Show(_ context.Context, opt *sonar.QualitygatesShowOptions) (v *sonar.QualitygatesShow, resp *http.Response, err error) {
	if m.ShowFn != nil {
		return m.ShowFn(opt)
	}

	return nil, nil, errNotImplemented
}

// UpdateCondition implements QualityGatesClient.UpdateCondition.
func (m *MockQualityGatesClient) UpdateCondition(_ context.Context, opt *sonar.QualitygatesUpdateConditionOptions) (resp *http.Response, err error) {
	if m.UpdateConditionFn != nil {
		return m.UpdateConditionFn(opt)
	}

	return nil, errNotImplemented
}
