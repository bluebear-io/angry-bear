package cli

import (
	"testing"
	"testing/fstest"
)

func TestCheckWebBuild(t *testing.T) {
	built := fstest.MapFS{"index.html": {Data: []byte("<html></html>")}}
	empty := fstest.MapFS{".gitkeep": {}}
	cases := []struct {
		name    string
		dist    fstest.MapFS
		dev     string
		wantErr bool
	}{
		{"a web build is served", built, "", false},
		{"no web build fails", empty, "", true},
		{"a dev server stands in for the build", empty, "http://127.0.0.1:5173", false},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if err := checkWebBuild(tc.dist, tc.dev); (err != nil) != tc.wantErr {
				t.Errorf("checkWebBuild = %v, want error %v", err, tc.wantErr)
			}
		})
	}
}
