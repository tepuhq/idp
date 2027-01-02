package s3store

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"net/url"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/aws/smithy-go"
	"github.com/tepuhq/idp/backend/internal/site"
)

var _ site.Store = (*Store)(nil)

type Store struct {
	client   *s3.Client
	endpoint *url.URL
	region   string
}

const (
	indexKey = "index.html"
	tagKey   = "managed-by"
	tagValue = "tepu"
)

// New creates a Store for the S3 at endpointUrl. An empty endpointUrl means
// real AWS, so the caller must check that this is what the user asked for.
func New(ctx context.Context, endpointUrl string) (*Store, error) {
	var endpoint *url.URL
	if endpointUrl != "" {
		var err error
		if endpoint, err = url.Parse(endpointUrl); err != nil {
			return nil, fmt.Errorf("parse endpoint: %w", err)
		}
	}

	cfg, err := config.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, fmt.Errorf("load AWS config: %w", err)
	}

	client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		if endpoint != nil {
			o.BaseEndpoint = aws.String(endpointUrl)
			o.UsePathStyle = true
		}
	})

	return &Store{client: client, endpoint: endpoint, region: cfg.Region}, nil
}

func (s *Store) Inspect(ctx context.Context, bucket string) (site.Inspection, error) {
	var in site.Inspection

	_, err := s.client.HeadBucket(ctx, &s3.HeadBucketInput{Bucket: aws.String(bucket)})
	if isNotFound(err) {
		return in, nil
	}
	if err != nil {
		return in, fmt.Errorf("head bucket: %w", err)
	}
	in.Exists = true

	tags, err := s.client.GetBucketTagging(ctx, &s3.GetBucketTaggingInput{Bucket: aws.String(bucket)})
	if hasCode(err, "NoSuchTagSet") {
		return in, nil // sem tags: não é do Tepu
	}
	if err != nil {
		return in, fmt.Errorf("get bucket tagging: %w", err)
	}
	for _, tag := range tags.TagSet {
		if aws.ToString(tag.Key) == tagKey && aws.ToString(tag.Value) == tagValue {
			in.Managed = true
		}
	}
	if !in.Managed {
		return in, nil
	}

	_, err = s.client.HeadObject(ctx, &s3.HeadObjectInput{Bucket: aws.String(bucket), Key: aws.String(indexKey)})
	if err != nil && !isNotFound(err) {
		return in, fmt.Errorf("head index: %w", err)
	}
	in.HasIndex = err == nil

	_, err = s.client.GetBucketWebsite(ctx, &s3.GetBucketWebsiteInput{Bucket: aws.String(bucket)})
	if err != nil && !hasCode(err, "NoSuchWebsiteConfiguration") {
		return in, fmt.Errorf("get bucket website: %w", err)
	}
	in.WebsiteEnabled = err == nil

	return in, nil
}

func (s *Store) CreateBucket(ctx context.Context, bucket string) error {
	_, err := s.client.CreateBucket(ctx, &s3.CreateBucketInput{
		Bucket: aws.String(bucket),
		CreateBucketConfiguration: &types.CreateBucketConfiguration{
			Tags: []types.Tag{
				{Key: aws.String(tagKey), Value: aws.String(tagValue)},
			},
		},
	})
	if err != nil {
		return fmt.Errorf("create bucket: %w", err)
	}
	return nil
}

func (s *Store) UploadIndex(ctx context.Context, bucket string, page []byte) error {
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:      aws.String(bucket),
		Key:         aws.String(indexKey),
		Body:        bytes.NewReader(page),
		ContentType: aws.String("text/html; charset=utf-8"),
	})
	if err != nil {
		return fmt.Errorf("put index: %w", err)
	}
	return nil
}

func (s *Store) EnableWebsite(ctx context.Context, bucket string) error {
	_, err := s.client.PutBucketWebsite(ctx, &s3.PutBucketWebsiteInput{
		Bucket: aws.String(bucket),
		WebsiteConfiguration: &types.WebsiteConfiguration{
			IndexDocument: &types.IndexDocument{
				Suffix: aws.String(indexKey),
			},
		},
	})
	if err != nil {
		return fmt.Errorf("put bucket website: %w", err)
	}
	return nil
}

func (s *Store) DeleteFiles(ctx context.Context, bucket string) error {
	pages := s3.NewListObjectsV2Paginator(s.client, &s3.ListObjectsV2Input{
		Bucket: aws.String(bucket),
	})
	for pages.HasMorePages() {
		page, err := pages.NextPage(ctx)
		if err != nil {
			return fmt.Errorf("list objects: %w", err)
		}
		for _, obj := range page.Contents {
			_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
				Bucket: aws.String(bucket),
				Key:    obj.Key,
			})
			if err != nil {
				return fmt.Errorf("delete object %q: %w", aws.ToString(obj.Key), err)
			}
		}
	}
	return nil
}

func (s *Store) DeleteBucket(ctx context.Context, bucket string) error {
	_, err := s.client.DeleteBucket(ctx, &s3.DeleteBucketInput{
		Bucket: aws.String(bucket),
	})
	if err != nil {
		return fmt.Errorf("delete bucket: %w", err)
	}
	return nil
}

func isNotFound(err error) bool {
	var nf *types.NotFound
	return errors.As(err, &nf)
}

func hasCode(err error, code string) bool {
	var apiErr smithy.APIError
	return errors.As(err, &apiErr) && apiErr.ErrorCode() == code
}
