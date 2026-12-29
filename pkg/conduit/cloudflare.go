package conduit

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"

	"github.com/maxence-charriere/go-app/v11/pkg/errors"
)

// CloudflarePurger implements [CachePurger] using Cloudflare's cache purge API.
// Purge targets the given paths under Endpoint. With no paths, it purges all
// cached content in the zone, including content outside Endpoint.
// Configure its fields before the first call to Purge.
type CloudflarePurger struct {
	// ZoneID identifies the Cloudflare zone whose cache is purged.
	ZoneID string

	// APIToken authenticates requests and must have Cache Purge permission
	// for the zone.
	APIToken string

	// Endpoint is the base URL for paths passed to Purge, such as
	// "https://example.com". It must include the scheme and host and must not
	// contain a query string or fragment. Trailing slashes are removed.
	// Endpoint is not used when purging the entire zone.
	Endpoint string

	// Transport sends requests to Cloudflare. If nil, [http.DefaultTransport]
	// is used.
	Transport http.RoundTripper

	// Encode encodes request bodies as JSON. If nil, [json.Marshal] is used.
	Encode func(any) ([]byte, error)

	// Decode decodes JSON response bodies. If nil, [json.Unmarshal] is used.
	Decode func([]byte, any) error

	initOnce sync.Once
}

func (p *CloudflarePurger) init() {
	if p.Transport == nil {
		p.Transport = http.DefaultTransport
	}

	if p.Encode == nil {
		p.Encode = json.Marshal
	}

	if p.Decode == nil {
		p.Decode = json.Unmarshal
	}

	p.Endpoint = strings.TrimRight(p.Endpoint, "/")
}

func (p *CloudflarePurger) Purge(ctx context.Context, paths ...string) error {
	p.initOnce.Do(p.init)

	urls := make([]string, 0, len(paths))
	for _, v := range paths {
		urls = append(urls, p.Endpoint+"/"+strings.TrimLeft(v, "/"))
	}

	body, err := p.Encode(struct {
		Files           []string `json:"files,omitempty,omitzero"`
		PurgeEverything bool     `json:"purge_everything,omitempty,omitzero"`
	}{
		Files:           urls,
		PurgeEverything: len(urls) == 0,
	})
	if err != nil {
		return errors.New("encoding urls failed").Wrap(err)
	}

	url := fmt.Sprintf("https://api.cloudflare.com/client/v4/zones/%s/purge_cache", p.ZoneID)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return errors.New("creating purge request failed").Wrap(err)
	}
	req.Header.Set("Authorization", "Bearer "+p.APIToken)
	req.Header.Set("Content-Type", "application/json")

	res, err := p.Transport.RoundTrip(req)
	if err != nil {
		return errors.New("purge request failed").Wrap(err)
	}
	defer res.Body.Close()

	body, err = io.ReadAll(res.Body)
	if err != nil {
		return errors.New("reading response body failed").Wrap(err)
	}

	var result struct {
		Success bool `json:"success"`
		Errors  []struct {
			Code    int    `json:"code"`
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err = p.Decode(body, &result); err != nil {
		return errors.New("decoding response body failed").Wrap(err)
	}

	if res.StatusCode < 200 || res.StatusCode >= 300 || !result.Success {
		err := errors.New("purge request was unsuccessful").
			WithTag("code", res.StatusCode).
			WithTag("status", res.Status).
			WithTag("errors", result.Errors)
		return err
	}

	return nil
}
