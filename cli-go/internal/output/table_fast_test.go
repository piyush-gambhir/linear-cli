package output

import (
	"bytes"
	"testing"
)

func TestTableFormattingEdgeCases(t *testing.T) {
	type item struct{ Name, State string }
	def := &TableDef{
		Headers: []string{"name", "state"},
		RowFunc: func(v any) []string { i := v.(item); return []string{i.Name, i.State} },
	}
	cases := []struct {
		name string
		data []item
		want string
	}{
		{
			name: "unicode and ascii",
			data: []item{{"build-東京", "SUCCESS"}, {"short", "FAILURE"}},
			want: "NAME        STATE    \nbuild-東京  SUCCESS  \nshort       FAILURE  \n",
		},
		{
			name: "empty slice",
			data: []item{},
			want: "NAME  STATE  \n",
		},
		{
			name: "multiline cell",
			data: []item{{"a\nb", "OK"}},
			want: "NAME  STATE  \na     OK     \nb            \n",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			if err := (&TableFormatter{Writer: &out}).FormatTable(tc.data, def); err != nil {
				t.Fatal(err)
			}
			if out.String() != tc.want {
				t.Fatalf("got  %q\nwant %q", out.String(), tc.want)
			}
		})
	}
}
