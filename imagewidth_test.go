package main

import (
	"strings"
	"testing"
)

func TestImageWidth(t *testing.T) {
	for _, tc := range []struct{ input, want string }{
		{`<p><img alt="中文" src="玉.png" style="max-width: 80%" /></p>`, "width: 80%"},
		{`<img style=' max-width: 64.5%; '/>`, "width: 64.5%"},
		{`<img width="25" style="max-width: 80%"/>`, ""},
		{`<img style="max-width: 80%; width:50%"/>`, ""},
		{`<img style="max-width: 400px"/>`, ""},
		{`<!-- <img style="max-width: 80%"/> --><p style="max-width: 50%">图</p>`, ""},
	} {
		got := string(fitImages([]byte(tc.input)))
		if tc.want == "" && got != tc.input || tc.want != "" && (strings.Contains(got, "max-width") || !strings.Contains(got, tc.want)) {
			t.Errorf("%s => %s", tc.input, got)
		}
	}
}
