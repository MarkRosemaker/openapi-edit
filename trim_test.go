package edit_test

import (
	"encoding/json/jsontext"
	"testing"

	edit "github.com/MarkRosemaker/openapi-edit"
)

func TestTrimExample(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		v        string
		maxItems int
		want     string
	}{
		{
			name:     "array shorter than the budget is untouched",
			v:        `[1,2]`,
			maxItems: 3,
			want:     `[1,2]`,
		},
		{
			name:     "one element per distinct object shape, in order, before padding",
			v:        `[{"a":1},{"a":2,"b":3},{"a":4},{"a":5,"b":6},{"a":7}]`,
			maxItems: 2,
			// element 0 ({"a":1}) covers shape {a}; element 1 ({"a":2,"b":3})
			// covers shape {a,b}. Budget of 2 is spent covering both shapes,
			// so nothing is left to pad with.
			want: `[{"a":1},{"a":2,"b":3}]`,
		},
		{
			name: "fewer distinct shapes than the budget pads with what comes next",
			v:    `[1,2,3,4]`,
			// every element has the same shape ("number"): the first pass
			// keeps only element 0, so the second pass pads with element 1.
			maxItems: 2,
			want:     `[1,2]`,
		},
		{
			name:     "a field null in most elements keeps one element that sets it",
			v:        `[{"a":1,"s":null},{"a":2,"s":null},{"a":3,"s":"ac"}]`,
			maxItems: 2,
			want:     `[{"a":1,"s":null},{"a":3,"s":"ac"}]`,
		},
		{
			name:     "a value that is sometimes a number and sometimes a string survives",
			v:        `[1,2,3,"Infinity",4]`,
			maxItems: 2,
			want:     `[1,"Infinity"]`,
		},
		{
			name:     "object key order is preserved",
			v:        `{"z":1,"a":2,"m":3}`,
			maxItems: 3,
			want:     `{"z":1,"a":2,"m":3}`,
		},
		{
			name:     "recurses into a kept element's own nested array",
			v:        `[{"id":1,"tags":[10,20,30,40]},{"id":2,"tags":[10,20,30,40]}]`,
			maxItems: 1,
			want:     `[{"id":1,"tags":[10]}]`,
		},
		{
			name:     "a bare scalar has nothing to trim",
			v:        `"foo"`,
			maxItems: 3,
			want:     `"foo"`,
		},
		{
			name:     "no budget is the default of three",
			v:        `[1,2,3,4,5]`,
			maxItems: 0,
			want:     `[1,2,3]`,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := edit.TrimExample(jsontext.Value(tc.v), tc.maxItems)
			if err != nil {
				t.Fatal(err)
			}

			if string(got) != tc.want {
				t.Errorf("got %s, want %s", got, tc.want)
			}
		})
	}
}

func TestTrimExample_InvalidJSON(t *testing.T) {
	t.Parallel()

	for _, v := range []string{`{not json`, ``, `[1] 2`, `{"a":1}}`} {
		if got, err := edit.TrimExample(jsontext.Value(v), 3); err == nil {
			t.Errorf("%q: expected an error, got %s", v, got)
		}
	}
}
