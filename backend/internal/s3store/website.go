package s3store

import (
	"fmt"
	"net/url"
	"strings"
)

// WebsiteURL returns the address S3 gives to the website of a bucket.
func (s *Store) WebsiteURL(bucket string) string {
	return websiteURL(s.endpoint, s.region, bucket)
}

// websiteURL builds the URL for Floci when endpoint is set, or for AWS when
// it is nil.
func websiteURL(endpoint *url.URL, region, bucket string) string {
	if endpoint == nil {
		return fmt.Sprintf("http://%s.s3-website%s%s.amazonaws.com/", bucket, regionSeparator(region), region)
	}

	// A subdomain does not work with an IP address, so the host is always localhost.
	host := fmt.Sprintf("%s.s3-website-%s.localhost", bucket, region)
	if port := endpoint.Port(); port != "" {
		host += ":" + port
	}
	return fmt.Sprintf("%s://%s/", endpoint.Scheme, host)
}

// regionSeparator returns "-" for the oldest AWS regions and "." for the others.
// See https://docs.aws.amazon.com/general/latest/gr/s3.html
func regionSeparator(region string) string {
	const dashRegions = " us-east-1 us-west-1 us-west-2 us-gov-west-1 sa-east-1 eu-west-1 ap-northeast-1 ap-southeast-1 ap-southeast-2 "
	if strings.Contains(dashRegions, " "+region+" ") {
		return "-"
	}
	return "."
}
