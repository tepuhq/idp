package site

import (
	"context"
	"errors"
	"slices"
	"testing"
)

// fakeStore keeps the state in memory and fails once in the step failOn.
type fakeStore struct {
	in     Inspection
	failOn string
	calls  []string
}

var errFake = errors.New("fake failure")

func (f *fakeStore) run(step string, apply func()) error {
	if f.failOn == step {
		f.failOn = ""
		return errFake
	}
	f.calls = append(f.calls, step)
	apply()
	return nil
}

func (f *fakeStore) Inspect(context.Context, string) (Inspection, error) { return f.in, nil }
func (f *fakeStore) WebsiteURL(bucket string) string                     { return "http://" + bucket + ".example/" }
func (f *fakeStore) CreateBucket(context.Context, string) error {
	return f.run("bucket", func() { f.in.Exists, f.in.Managed = true, true })
}
func (f *fakeStore) UploadIndex(context.Context, string, []byte) error {
	return f.run("index", func() { f.in.HasIndex = true })
}
func (f *fakeStore) EnableWebsite(context.Context, string) error {
	return f.run("website", func() { f.in.WebsiteEnabled = true })
}
func (f *fakeStore) DeleteFiles(context.Context, string) error {
	return f.run("delete files", func() { f.in.HasIndex = false })
}
func (f *fakeStore) DeleteBucket(context.Context, string) error {
	return f.run("delete bucket", func() { f.in = Inspection{} })
}

// A failed creation keeps the finished steps, and the retry runs only the others.
func TestCreate_FailAndResume(t *testing.T) {
	for _, step := range []string{"bucket", "index", "website"} {
		t.Run(step, func(t *testing.T) {
			store := &fakeStore{failOn: step}
			svc := NewService(store)

			_, err := svc.Create(t.Context(), "demo", "Hello")
			var stepErr *StepError
			if !errors.As(err, &stepErr) || stepErr.Step != step {
				t.Fatalf("got %v, want a StepError in %q", err, step)
			}

			got, err := svc.Create(t.Context(), "demo", "Hello")
			if err != nil {
				t.Fatal(err)
			}
			if got.Status != StatusReady || got.URL != "http://tepu-site-demo.example/" {
				t.Errorf("got %+v, want a ready site with a URL", got)
			}
			if want := []string{"bucket", "index", "website"}; !slices.Equal(store.calls, want) {
				t.Errorf("calls = %v, want %v", store.calls, want)
			}
		})
	}
}

// Requests that must stop before changing anything.
func TestService_Refuses(t *testing.T) {
	ready := Inspection{Exists: true, Managed: true, HasIndex: true, WebsiteEnabled: true}
	unmanaged := Inspection{Exists: true}

	create := func(name string) func(*Service) error {
		return func(s *Service) error { _, err := s.Create(context.Background(), name, "Hello"); return err }
	}
	remove := func(s *Service) error { return s.Delete(context.Background(), "demo") }

	tests := []struct {
		name string
		in   Inspection
		call func(*Service) error
		want error
	}{
		{"create with an invalid name", Inspection{}, create("Bad_Name"), ErrInvalid},
		{"create a ready site", ready, create("demo"), ErrAlreadyExists},
		{"create over an unmanaged bucket", unmanaged, create("demo"), ErrNotManaged},
		{"delete a missing site", Inspection{}, remove, ErrNotFound},
		{"delete an unmanaged bucket", unmanaged, remove, ErrNotManaged},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := &fakeStore{in: tt.in}
			if err := tt.call(NewService(store)); !errors.Is(err, tt.want) {
				t.Errorf("got %v, want %v", err, tt.want)
			}
			if len(store.calls) > 0 {
				t.Errorf("unexpected changes: %v", store.calls)
			}
		})
	}
}
