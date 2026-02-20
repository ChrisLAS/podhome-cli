package cmd

import "testing"

func TestValidateHTTPURL(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		wantErr bool
	}{
		{name: "https valid", value: "https://example.com/a.mp3", wantErr: false},
		{name: "http valid", value: "http://example.com", wantErr: false},
		{name: "missing host", value: "https:///foo", wantErr: true},
		{name: "wrong scheme", value: "ftp://example.com", wantErr: true},
		{name: "not url", value: "::::", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validateHTTPURL("--url", tt.value)
			if (err != nil) != tt.wantErr {
				t.Fatalf("validateHTTPURL(%q) error = %v, wantErr=%v", tt.value, err, tt.wantErr)
			}
		})
	}
}
