//go:build integration

package s3store

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/tepuhq/idp/backend/internal/flocitest"
	"github.com/tepuhq/idp/backend/internal/site"
)

func TestCreateSteps_Floci(t *testing.T) {
	t.Setenv("AWS_ACCESS_KEY_ID", "test")
	t.Setenv("AWS_SECRET_ACCESS_KEY", "test")
	t.Setenv("AWS_REGION", "us-east-1")

	ctx := context.Background()
	bucket := "tepu-site-lab"

	s, err := New(ctx, flocitest.StartFloci(t))
	if err != nil {
		t.Fatal(err)
	}

	check := func(step string, want site.Inspection) {
		t.Helper()
		got, err := s.Inspect(ctx, bucket)
		if err != nil {
			t.Fatalf("%s: %v", step, err)
		}
		if got != want {
			t.Fatalf("%s: got %+v, want %+v", step, got, want)
		}
	}

	check("before", site.Inspection{})

	if err := s.CreateBucket(ctx, bucket); err != nil {
		t.Fatal(err)
	}
	check("bucket", site.Inspection{Exists: true, Managed: true})

	if err := s.UploadIndex(ctx, bucket, []byte("<h1>Hello</h1>")); err != nil {
		t.Fatal(err)
	}
	check("index", site.Inspection{Exists: true, Managed: true, HasIndex: true})

	if err := s.EnableWebsite(ctx, bucket); err != nil {
		t.Fatal(err)
	}
	check("website", site.Inspection{Exists: true, Managed: true, HasIndex: true, WebsiteEnabled: true})
	checkWebsite(t, s, bucket, "<h1>Hello</h1>")

	_, err = s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket: aws.String(bucket),
		Key:    aws.String("extra.md"),
		Body:   strings.NewReader("extra"),
	})
	if err != nil {
		t.Fatal(err)
	}

	if err := s.DeleteFiles(ctx, bucket); err != nil {
		t.Fatal(err)
	}
	check("files deleted", site.Inspection{Exists: true, Managed: true, WebsiteEnabled: true})

	if err := s.DeleteBucket(ctx, bucket); err != nil {
		t.Fatal(err)
	}
	check("bucket deleted", site.Inspection{})
}

// checkWebsite requests the page at WebsiteURL. The connection goes straight to
// Floci, because not every system resolves subdomains of localhost.
func checkWebsite(t *testing.T, s *Store, bucket, want string) {
	t.Helper()

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, s.WebsiteURL(bucket), nil)
	if err != nil {
		t.Fatal(err)
	}
	req.Host = req.URL.Host
	req.URL.Host = s.endpoint.Host

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatal(err)
	}
	if resp.StatusCode != http.StatusOK || string(body) != want {
		t.Errorf("GET %s: got %d %q, want 200 %q", req.Host, resp.StatusCode, body, want)
	}
}
