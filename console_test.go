package toolscript

import (
	"context"
	"strings"
	"testing"
)

func TestConsoleBoundsRepeatedText(t *testing.T) {
	const wide = `const s = "x".repeat(1000); const a = []; for (let i = 0; i < 50; i++) a.push(s); `
	for name, tc := range map[string]struct {
		code string
		max  int
		want string
	}{
		"repeated string":      {wide + `console.log(a);`, 10_000, consoleTooLarge},
		"repeated key":         {`const a = []; const o = {["k".repeat(1000)]: 1}; for (let i = 0; i < 50; i++) a.push(o); console.log(a);`, 10_000, consoleTooLarge},
		"repeated host result": {`const r = bash("x"); const a = []; for (let i = 0; i < 50; i++) a.push(r); console.log(a);`, 10_000, consoleTooLarge},
		"many arguments":       {wide + `console.log(...a);`, 1_500, strings.Repeat("x", 1000) + " " + consoleTooLarge},
		"within the bound":     {`const s = "ab"; console.log([s, s], {s}, s);`, 10_000, `["ab","ab"] {"s":"ab"} ab`},
	} {
		t.Run(name, func(t *testing.T) {
			p, err := Compile(tc.code, hostOptions())
			if err != nil {
				t.Fatal(err)
			}
			var got string
			_, err = p.Execute(t.Context(), ExecuteOptions{
				MaxStringBytes: tc.max,
				Console:        func(_, line string) { got = line },
				HostDispatch: func(context.Context, string, []any) (any, error) {
					out := struct {
						Stdout string `json:"stdout"`
					}{strings.Repeat("y", 1000)}
					return &Object{Fields: map[string]any{"stdout": out.Stdout}, Export: out}, nil
				},
			})
			if err != nil {
				t.Fatal(err)
			}
			if got != tc.want {
				t.Errorf("logged %d bytes: %.80q", len(got), got)
			}
		})
	}
}
