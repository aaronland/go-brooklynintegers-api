package api

import (
	"context"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"strconv"

	"github.com/sfomuseum/id"
	"github.com/cenkalti/backoff/v4"
	"go.uber.org/ratelimit"
)

var _ id.Provider[int64] = (*Client)(nil)

func init() {
	id.MustRegisterProvider[int64]("brooklynintegers", NewClient)
}

type Client struct {
	http_client  *http.Client
	scheme       string
	host         string
	endpoint     string
	rate_limiter ratelimit.Limiter
}

func NewClient(ctx context.Context, uri string) (*Client, error) {

	scheme := "https"
	host := "api.brooklynintegers.com"
	endpoint := "/rest"
	limit := 10
	
	u, err := url.Parse(uri)
	
	if err != nil {
		return nil, err
	}
	
	if u.Scheme != "brooklynintegers" {

		scheme = u.Scheme
		host = u.Host
		endpoint = u.Path

		q := u.Query()

		if q.Has("limit") {

			v, err := strconv.Atoi(q.Get("limit"))

			if err != nil {
				return nil, err
			}

			limit = v
		}
	}
	
	http_client := &http.Client{}
	rl := ratelimit.New(limit)

	cl := &Client{
		scheme:       scheme,
		host:         host,
		endpoint:     endpoint,
		http_client:  http_client,
		rate_limiter: rl,
	}

	return cl, nil
}

func (client *Client) NextInt(ctx context.Context) (int64, error) {
	return client.NewId(ctx)
}

func (client *Client) NewId(ctx context.Context) (int64, error) {

	params := url.Values{}
	method := "brooklyn.integers.create"

	var next_id int64

	cb := func() error {

		rsp, err := client.executeMethod(ctx, method, &params)

		if err != nil {
			return err
		}

		i, err := rsp.Int()

		if err != nil {
			log.Println(err)
			return err
		}

		next_id = i
		return nil
	}

	bo := backoff.NewExponentialBackOff()

	err := backoff.Retry(cb, bo)

	if err != nil {
		return -1, fmt.Errorf("Failed to execute method (%s), %w", method, err)
	}

	return next_id, nil
}

func (client *Client) Close() error {
	return nil
}

func (client *Client) executeMethod(ctx context.Context, method string, params *url.Values) (*Response, error) {

	client.rate_limiter.Take()

	params.Set("method", method)
	
	u := url.URL{}
	u.Scheme = client.scheme
	u.Host = client.host
	u.Path = client.endpoint

	u.RawQuery = params.Encode()
	
	req, err := http.NewRequestWithContext(ctx, "POST", u.String(), nil)

	if err != nil {
		return nil, fmt.Errorf("Failed to create request (%s), %w", u.String(), err)
	}

	req.URL.RawQuery = (*params).Encode()

	req.Header.Add("Accept-Encoding", "gzip")

	rsp, err := client.http_client.Do(req)

	if err != nil {
		return nil, fmt.Errorf("Failed to create request (%s), %w", u.String(), err)
	}

	defer rsp.Body.Close()

	body, err := io.ReadAll(rsp.Body)

	if err != nil {
		return nil, fmt.Errorf("Failed to read response, %w", err)
	}

	r := Response{
		raw: body,
	}

	return &r, nil
}
