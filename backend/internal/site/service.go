package site

import "context"

type Service struct {
	store Store
}

const (
	StatusReady      = "ready"
	StatusIncomplete = "incomplete"
)

type Site struct {
	Name   string
	Status string
	URL    string // empty unless the site is ready
	Steps  []Step
}

type Step struct {
	Name string
	Done bool
}

func NewService(store Store) *Service {
	return &Service{store: store}
}

func bucketName(name string) string {
	return "tepu-site-" + name
}

// newSite describes the state found in S3.
func (s *Service) newSite(name string, in Inspection) Site {
	site := Site{
		Name:   name,
		Status: StatusIncomplete,
		Steps: []Step{
			{Name: "bucket", Done: in.Exists && in.Managed},
			{Name: "index", Done: in.HasIndex},
			{Name: "website", Done: in.WebsiteEnabled},
		},
	}
	if in.Exists && in.Managed && in.HasIndex && in.WebsiteEnabled {
		site.Status = StatusReady
		site.URL = s.store.WebsiteURL(bucketName(name))
	}
	return site
}

func (s *Service) Get(ctx context.Context, name string) (Site, error) {
	if err := ValidateName(name); err != nil {
		return Site{}, err
	}

	in, err := s.store.Inspect(ctx, bucketName(name))
	if err != nil {
		return Site{}, &StepError{Step: "inspect", Err: err}
	}
	if !in.Exists {
		return Site{}, ErrNotFound
	}
	if !in.Managed {
		return Site{}, ErrNotManaged
	}
	return s.newSite(name, in), nil
}

func (s *Service) Create(ctx context.Context, name, title string) (Site, error) {
	if err := ValidateName(name); err != nil {
		return Site{}, err
	}
	title, err := NormalizeTitle(title)
	if err != nil {
		return Site{}, err
	}
	page, err := RenderPage(title)
	if err != nil {
		return Site{}, err
	}

	bucket := bucketName(name)
	in, err := s.store.Inspect(ctx, bucket)
	if err != nil {
		return Site{}, &StepError{Step: "inspect", Err: err}
	}
	if in.Exists && !in.Managed {
		return Site{}, ErrNotManaged
	}
	if s.newSite(name, in).Status == StatusReady {
		return Site{}, ErrAlreadyExists
	}

	if !in.Exists {
		if err := s.store.CreateBucket(ctx, bucket); err != nil {
			return Site{}, &StepError{Step: "bucket", Err: err}
		}
	}
	if !in.HasIndex {
		if err := s.store.UploadIndex(ctx, bucket, page); err != nil {
			return Site{}, &StepError{Step: "index", Err: err}
		}
	}
	if !in.WebsiteEnabled {
		if err := s.store.EnableWebsite(ctx, bucket); err != nil {
			return Site{}, &StepError{Step: "website", Err: err}
		}
	}

	return s.Get(ctx, name)
}

func (s *Service) Delete(ctx context.Context, name string) error {
	if err := ValidateName(name); err != nil {
		return err
	}

	bucket := bucketName(name)

	in, err := s.store.Inspect(ctx, bucket)
	if err != nil {
		return &StepError{Step: "inspect", Err: err}
	}
	if !in.Exists {
		return ErrNotFound
	}
	if !in.Managed {
		return ErrNotManaged
	}

	if err := s.store.DeleteFiles(ctx, bucket); err != nil {
		return &StepError{Step: "files", Err: err}
	}
	if err := s.store.DeleteBucket(ctx, bucket); err != nil {
		return &StepError{Step: "bucket", Err: err}
	}
	return nil
}
