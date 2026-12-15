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

// Package proofkit provides the generators and checks shared by the proofs.
package proofkit

import (
	"math/rand"
	"reflect"
	"testing"

	"sigs.k8s.io/randfill"
)

// Iterations is the number of random cases each randomized check runs.
const Iterations = 20000

// alphabet is the domain random strings are drawn from. It is kept tiny so
// that random specs and observations often agree, which is where the
// interesting cases of comparison and late-initialization functions lie.
var alphabet = []string{"", "a", "b"}

// NewFiller returns a deterministic randfill.Filler biased towards small
// domains: strings are drawn from alphabet, integers from {0, 1, 2}, and
// pointers, slices and maps are nil a quarter of the time.
func NewFiller(seed uint64) *randfill.Filler {
	return randfill.New().
		RandSource(rand.NewSource(int64(seed))).
		NilChance(0.25).
		NumElements(0, 3).
		Funcs(
			func(s *string, c randfill.Continue) { *s = alphabet[c.Intn(len(alphabet))] },
			func(i *int, c randfill.Continue) { *i = c.Intn(3) },
			func(i *int32, c randfill.Continue) { *i = int32(c.Intn(3)) },
			func(i *int64, c randfill.Continue) { *i = int64(c.Intn(3)) },
		)
}

// ForAll runs check on Iterations random values of T, reporting the first
// failing value. check returns a description of the violation, or "" when
// the property holds.
func ForAll[T any](t *testing.T, seed uint64, check func(value *T) string) {
	t.Helper()

	filler := NewFiller(seed)

	for range Iterations {
		value := new(T)
		filler.Fill(value)

		if violation := check(value); violation != "" {
			t.Fatalf("counterexample %#v: %s", value, violation)
		}
	}
}

// ForAll2 is ForAll for pairs of values.
func ForAll2[A, B any](t *testing.T, seed uint64, check func(a *A, b *B) string) {
	t.Helper()

	filler := NewFiller(seed)

	for range Iterations {
		a, b := new(A), new(B)
		filler.Fill(a)
		filler.Fill(b)

		if violation := check(a, b); violation != "" {
			t.Fatalf("counterexample\n  a = %#v\n  b = %#v\n%s", a, b, violation)
		}
	}
}

// NormalizeEmpty returns a deep copy of value in which every pointer to an
// empty string, empty slice or empty map is replaced by nil, and every empty
// slice or map by nil. Two values equal after normalization serialize to
// manifests that only differ by fields set to an empty value.
func NormalizeEmpty[T any](value *T) *T {
	if value == nil {
		return nil
	}

	copied := reflect.New(reflect.TypeFor[T]())
	copied.Elem().Set(normalize(reflect.ValueOf(value).Elem()))

	return copied.Interface().(*T)
}

// normalize returns the normalized deep copy of v, see NormalizeEmpty.
func normalize(v reflect.Value) reflect.Value {
	out := reflect.New(v.Type()).Elem()

	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return out
		}

		inner := normalize(v.Elem())
		if isEmptyContainer(inner) {
			return out
		}

		ptr := reflect.New(v.Type().Elem())
		ptr.Elem().Set(inner)
		out.Set(ptr)
	case reflect.Struct:
		for i := range v.NumField() {
			if out.Field(i).CanSet() {
				out.Field(i).Set(normalize(v.Field(i)))
			}
		}
	case reflect.Slice:
		if v.Len() == 0 {
			return out
		}

		s := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
		for i := range v.Len() {
			s.Index(i).Set(normalize(v.Index(i)))
		}

		out.Set(s)
	case reflect.Map:
		if v.Len() == 0 {
			return out
		}

		m := reflect.MakeMapWithSize(v.Type(), v.Len())
		for iter := v.MapRange(); iter.Next(); {
			m.SetMapIndex(iter.Key(), normalize(iter.Value()))
		}

		out.Set(m)
	default:
		out.Set(v)
	}

	return out
}

// isEmptyContainer reports whether v is an empty string, slice or map.
func isEmptyContainer(v reflect.Value) bool {
	switch v.Kind() {
	case reflect.String, reflect.Slice, reflect.Map:
		return v.Len() == 0
	default:
		return false
	}
}

// DeepCopy returns a deep copy of value, preserving the distinction between
// nil and empty pointers, slices and maps.
func DeepCopy[T any](value *T) *T {
	if value == nil {
		return nil
	}

	copied := reflect.New(reflect.TypeFor[T]())
	copied.Elem().Set(deepCopy(reflect.ValueOf(value).Elem()))

	return copied.Interface().(*T)
}

// deepCopy returns a deep copy of v.
func deepCopy(v reflect.Value) reflect.Value {
	out := reflect.New(v.Type()).Elem()

	switch v.Kind() {
	case reflect.Pointer:
		if v.IsNil() {
			return out
		}

		ptr := reflect.New(v.Type().Elem())
		ptr.Elem().Set(deepCopy(v.Elem()))
		out.Set(ptr)
	case reflect.Struct:
		for i := range v.NumField() {
			if out.Field(i).CanSet() {
				out.Field(i).Set(deepCopy(v.Field(i)))
			} else {
				return v
			}
		}
	case reflect.Slice:
		if v.IsNil() {
			return out
		}

		s := reflect.MakeSlice(v.Type(), v.Len(), v.Len())
		for i := range v.Len() {
			s.Index(i).Set(deepCopy(v.Index(i)))
		}

		out.Set(s)
	case reflect.Map:
		if v.IsNil() {
			return out
		}

		m := reflect.MakeMapWithSize(v.Type(), v.Len())
		for iter := v.MapRange(); iter.Next(); {
			m.SetMapIndex(iter.Key(), deepCopy(iter.Value()))
		}

		out.Set(m)
	default:
		out.Set(v)
	}

	return out
}

// OverwrittenPaths returns the paths, in dotted field notation without
// indices, where after differs from before although before was set there: a
// non-nil pointer, slice or map, or a non-empty string. Set fields of other
// kinds (booleans, numbers) are compared directly.
func OverwrittenPaths[T any](before, after *T) []string {
	var paths []string

	walkOverwrites(reflect.ValueOf(before).Elem(), reflect.ValueOf(after).Elem(), "", &paths)

	return paths
}

// walkOverwrites appends to paths every path below prefix where after
// overwrites a value set in before.
func walkOverwrites(before, after reflect.Value, prefix string, paths *[]string) {
	join := func(name string) string {
		if prefix == "" {
			return name
		}

		return prefix + "." + name
	}

	switch before.Kind() {
	case reflect.Pointer:
		if before.IsNil() {
			return
		}

		if after.IsNil() {
			*paths = append(*paths, prefix)

			return
		}

		walkOverwrites(before.Elem(), after.Elem(), prefix, paths)
	case reflect.Struct:
		for i := range before.NumField() {
			if !before.Type().Field(i).IsExported() {
				continue
			}

			walkOverwrites(before.Field(i), after.Field(i), join(before.Type().Field(i).Name), paths)
		}
	case reflect.Slice:
		if before.IsNil() {
			return
		}

		if after.Len() != before.Len() {
			*paths = append(*paths, prefix)

			return
		}

		for i := range before.Len() {
			walkOverwrites(before.Index(i), after.Index(i), prefix, paths)
		}
	case reflect.Map:
		if before.IsNil() {
			return
		}

		if after.Len() != before.Len() {
			*paths = append(*paths, prefix)

			return
		}

		for iter := before.MapRange(); iter.Next(); {
			value := after.MapIndex(iter.Key())
			if !value.IsValid() {
				*paths = append(*paths, prefix)

				continue
			}

			walkOverwrites(iter.Value(), value, prefix, paths)
		}
	case reflect.String:
		if before.Len() != 0 && before.String() != after.String() {
			*paths = append(*paths, prefix)
		}
	case reflect.Interface:
		if !before.IsNil() && !reflect.DeepEqual(before.Interface(), after.Interface()) {
			*paths = append(*paths, prefix)
		}
	default:
		if before.CanInterface() && !reflect.DeepEqual(before.Interface(), after.Interface()) {
			*paths = append(*paths, prefix)
		}
	}
}

// SharedMemory returns a description of the first slice or map backing
// array reachable from a that is also reachable from b, or "" when they share
// none. Pointers are not reported: they only matter through what they point
// to, which is reported instead.
func SharedMemory[A, B any](a *A, b *B) string {
	seen := map[uintptr]string{}
	collectBacking(reflect.ValueOf(a).Elem(), "spec", seen)

	var found string

	findBacking(reflect.ValueOf(b).Elem(), "observation", seen, &found)

	return found
}

// collectBacking records in seen the backing arrays of the slices and maps
// reachable from v.
func collectBacking(v reflect.Value, path string, seen map[uintptr]string) {
	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			collectBacking(v.Elem(), path, seen)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			if v.Type().Field(i).IsExported() {
				collectBacking(v.Field(i), path+"."+v.Type().Field(i).Name, seen)
			}
		}
	case reflect.Slice:
		if v.Cap() > 0 {
			seen[v.Pointer()] = path
		}

		for i := range v.Len() {
			collectBacking(v.Index(i), path, seen)
		}
	case reflect.Map:
		if !v.IsNil() {
			seen[v.Pointer()] = path
		}

		for iter := v.MapRange(); iter.Next(); {
			collectBacking(iter.Value(), path, seen)
		}
	}
}

// findBacking sets found to the first backing array reachable from v that
// is recorded in seen.
func findBacking(v reflect.Value, path string, seen map[uintptr]string, found *string) {
	if *found != "" {
		return
	}

	switch v.Kind() {
	case reflect.Pointer:
		if !v.IsNil() {
			findBacking(v.Elem(), path, seen, found)
		}
	case reflect.Struct:
		for i := range v.NumField() {
			if v.Type().Field(i).IsExported() {
				findBacking(v.Field(i), path+"."+v.Type().Field(i).Name, seen, found)
			}
		}
	case reflect.Slice:
		if other, ok := seen[v.Pointer()]; ok && v.Cap() > 0 {
			*found = other + " and " + path
		}

		for i := range v.Len() {
			findBacking(v.Index(i), path, seen, found)
		}
	case reflect.Map:
		if other, ok := seen[v.Pointer()]; ok && !v.IsNil() {
			*found = other + " and " + path
		}

		for iter := v.MapRange(); iter.Next(); {
			findBacking(iter.Value(), path, seen, found)
		}
	}
}
