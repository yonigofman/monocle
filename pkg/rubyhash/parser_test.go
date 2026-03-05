package rubyhash

import (
	"reflect"
	"testing"
)

func TestParse(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    interface{}
		wantErr bool
	}{
		{
			name:  "empty hash",
			input: "{}",
			want:  map[string]interface{}{},
		},
		{
			name:  "simple hash with symbols and strings",
			input: "{:foo => \"bar\", \"baz\" => :qux}",
			want: map[string]interface{}{
				"foo": "bar",
				"baz": "qux",
			},
		},
		{
			name:  "nested hash",
			input: "{:outer => {:inner => 123}}",
			want: map[string]interface{}{
				"outer": map[string]interface{}{
					"inner": int64(123),
				},
			},
		},
		{
			name:  "array of values",
			input: "[1, \"two\", :three, nil, true, false]",
			want: []interface{}{
				int64(1),
				"two",
				"three",
				nil,
				true,
				false,
			},
		},
		{
			name:  "complex nested structure",
			input: "{:projects => [\"app1\", \"app2\"], :status => \"affected\", :count => 2}",
			want: map[string]interface{}{
				"projects": []interface{}{"app1", "app2"},
				"status":   "affected",
				"count":    int64(2),
			},
		},
		{
			name:  "ruby 1.9 style hash labels",
			input: "{foo: \"bar\", baz: 1.5}",
			want: map[string]interface{}{
				"foo": "bar",
				"baz": 1.5,
			},
		},
		{
			name:  "negative numbers and floats",
			input: "{:pos => 1.2, :neg => -5, :neg_float => -0.5}",
			want: map[string]interface{}{
				"pos":       1.2,
				"neg":       int64(-5),
				"neg_float": -0.5,
			},
		},
		{
			name:  "escaped strings",
			input: "{\"key\" => \"value with \\\"quotes\\\"\"}",
			want: map[string]interface{}{
				"key": "value with \"quotes\"",
			},
		},
		{
			name:    "unterminated string error",
			input:   "\"unterminated",
			want:    "unterminated",
			wantErr: true,
		},
		{
			name:    "unexpected end of input in hash",
			input:   "{:foo => ",
			want:    map[string]interface{}{"foo": nil},
			wantErr: true,
		},
		{
			name:    "unexpected end of input in array",
			input:   "[1, 2, ",
			want:    []interface{}{int64(1), int64(2)},
			wantErr: true,
		},
		{
			name:  "single quoted strings",
			input: "{'foo' => 'bar'}",
			want: map[string]interface{}{
				"foo": "bar",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Parse(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("Parse() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Parse() got = %v, want %v", got, tt.want)
			}
		})
	}
}
