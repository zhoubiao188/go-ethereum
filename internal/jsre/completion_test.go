// Copyright 2016 The go-ethereum Authors
// This file is part of the go-ethereum library.
//
// The go-ethereum library is free software: you can redistribute it and/or modify
// it under the terms of the GNU Lesser General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// The go-ethereum library is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
// GNU Lesser General Public License for more details.
//
// You should have received a copy of the GNU Lesser General Public License
// along with the go-ethereum library. If not, see <http://www.gnu.org/licenses/>.

package jsre

import (
	"os"
	"reflect"
	"testing"

	"github.com/dop251/goja"
)

func TestCompleteKeywords(t *testing.T) {
	t.Parallel()

	re := New("", os.Stdout)
	re.Run(`
		function theClass() {
			this.foo = 3;
			this.gazonk = {xyz: 4};
		}
		theClass.prototype.someMethod = function () {};
  		var x = new theClass();
  		var y = new theClass();
		y.someMethod = function override() {};
	`)

	var tests = []struct {
		input string
		want  []string
	}{
		{
			input: "St",
			want:  []string{"String"},
		},
		{
			input: "x",
			want:  []string{"x."},
		},
		{
			input: "x.someMethod",
			want:  []string{"x.someMethod("},
		},
		{
			input: "x.",
			want: []string{
				"x.constructor",
				"x.foo",
				"x.gazonk",
				"x.someMethod",
			},
		},
		{
			input: "y.",
			want: []string{
				"y.constructor",
				"y.foo",
				"y.gazonk",
				"y.someMethod",
			},
		},
		{
			input: "x.gazonk.",
			want: []string{
				"x.gazonk.__proto__",
				"x.gazonk.constructor",
				"x.gazonk.hasOwnProperty",
				"x.gazonk.isPrototypeOf",
				"x.gazonk.propertyIsEnumerable",
				"x.gazonk.toLocaleString",
				"x.gazonk.toString",
				"x.gazonk.valueOf",
				"x.gazonk.xyz",
			},
		},
	}
	for _, test := range tests {
		t.Run(test.input, func(t *testing.T) {
			t.Parallel()

			cs := re.CompleteKeywords(test.input)
			if !reflect.DeepEqual(cs, test.want) {
				t.Errorf("wrong completions for %q\ngot  %v\nwant %v", test.input, cs, test.want)
			}
		})
	}
}

// TestCompleteKeywordsThrowingUserCode checks that completion survives user
// code that throws while the property path is resolved or the keys of the
// target are listed. Completion is best effort, so the failed step just yields
// no suggestions.
func TestCompleteKeywordsThrowingUserCode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		setup string
		line  string
	}{
		{
			name:  "getter on the path",
			setup: `var o = {}; Object.defineProperty(o, "x", {get: function() { throw new Error("boom") }})`,
			line:  "o.x.y",
		},
		{
			name:  "getter below a property",
			setup: `var o = {a: {}}; Object.defineProperty(o.a, "b", {get: function() { throw new Error("boom") }})`,
			line:  "o.a.b.c",
		},
		{
			name:  "proxy ownKeys trap",
			setup: `var p = new Proxy({a: 1}, {ownKeys: function() { throw new Error("boom") }})`,
			line:  "p.",
		},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			vm := goja.New()
			if _, err := vm.RunString(test.setup); err != nil {
				t.Fatalf("setup failed: %v", err)
			}
			defer func() {
				if r := recover(); r != nil {
					t.Errorf("completion of %q panicked: %v", test.line, r)
				}
			}()
			if got := getCompletions(vm, test.line); len(got) != 0 {
				t.Errorf("unexpected completions for %q: %v", test.line, got)
			}
		})
	}
}
