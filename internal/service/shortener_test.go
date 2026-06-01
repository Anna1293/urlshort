package service

import "testing"

func TestNormalizeURL(t *testing.T) {
	tests := []struct {
		in    string
		ok    bool
		want  string
	}{
		{"https://example.com/path", true, "https://example.com/path"},
		{"example.com", true, "https://example.com"},
		{"", false, ""},
		{"ftp://x.com", false, ""},
		{"not a url", false, ""},
	}
	for _, tt := range tests {
		got, err := normalizeURL(tt.in)
		if tt.ok && err != nil {
			t.Fatalf("%q: unexpected err %v", tt.in, err)
		}
		if !tt.ok && err == nil {
			t.Fatalf("%q: expected error", tt.in)
		}
		if tt.ok && got != tt.want {
			t.Fatalf("%q: got %q want %q", tt.in, got, tt.want)
		}
	}
}
