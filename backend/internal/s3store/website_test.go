package s3store

import (
	"net/url"
	"testing"
)

func TestWebsiteURL(t *testing.T) {
	tests := []struct {
		name, endpoint, region, want string
	}{
		{"Floci", "http://localhost:4566", "us-east-1", "http://b.s3-website-us-east-1.localhost:4566/"},
		{"Floci by IP and another port", "http://127.0.0.1:5000", "us-east-1", "http://b.s3-website-us-east-1.localhost:5000/"},
		{"AWS region with a dash", "", "us-east-1", "http://b.s3-website-us-east-1.amazonaws.com/"},
		{"AWS region with a dot", "", "us-east-2", "http://b.s3-website.us-east-2.amazonaws.com/"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var endpoint *url.URL
			if tt.endpoint != "" {
				var err error
				if endpoint, err = url.Parse(tt.endpoint); err != nil {
					t.Fatal(err)
				}
			}
			if got := websiteURL(endpoint, tt.region, "b"); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
