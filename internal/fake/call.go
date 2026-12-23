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
	"errors"
	"net/http"
)

// errNotImplemented is returned by mock methods whose function is not set.
var errNotImplemented = errors.New("mock function not implemented")

// respond0 calls mockFn, or returns errNotImplemented when it is nil.
func respond0(mockFn func() (*http.Response, error)) (*http.Response, error) {
	if mockFn == nil {
		return nil, errNotImplemented
	}

	return mockFn()
}

// respond calls mockFn with arg, or returns errNotImplemented when it is nil.
func respond[A any](mockFn func(A) (*http.Response, error), arg A) (*http.Response, error) {
	if mockFn == nil {
		return nil, errNotImplemented
	}

	return mockFn(arg)
}

// result0 calls mockFn, or returns errNotImplemented when it is nil.
func result0[R any](mockFn func() (R, *http.Response, error)) (R, *http.Response, error) {
	if mockFn == nil {
		var zero R

		return zero, nil, errNotImplemented
	}

	return mockFn()
}

// result calls mockFn with arg, or returns errNotImplemented when it is nil.
func result[A, R any](mockFn func(A) (R, *http.Response, error), arg A) (R, *http.Response, error) {
	if mockFn == nil {
		var zero R

		return zero, nil, errNotImplemented
	}

	return mockFn(arg)
}

// result2 calls mockFn with both arguments, or returns errNotImplemented when
// it is nil.
func result2[A, B, R any](mockFn func(A, B) (R, *http.Response, error), first A, second B) (R, *http.Response, error) {
	if mockFn == nil {
		var zero R

		return zero, nil, errNotImplemented
	}

	return mockFn(first, second)
}
