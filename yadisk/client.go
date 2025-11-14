package yadisk

import (
	"bytes"
	"encoding/json"
	"golang.org/x/net/context"
	"io"
	"net/http"
	"net/url"
	"path"
	"time"
)

const (
	defaultBaseURL = "https://cloud-api.yandex.net/"
	apiVersion     = "1"
)

type Client struct {
	HTTPClient  *http.Client
	AccessToken string
	BaseURL     *url.URL
	Disk        *DiskService
	Resources   *ResourcesService
}

type service struct{ client *Client }

func NewClient(accessToken string) *Client {
	baseURL, _ := url.Parse(defaultBaseURL)

	httpClient := &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			MaxIdleConns:       50,
			MaxConnsPerHost:    100,
			IdleConnTimeout:    90 * time.Second,
			DisableCompression: false,
			ForceAttemptHTTP2:  true,
		},
	}

	c := &Client{
		HTTPClient:  httpClient,
		BaseURL:     baseURL,
		AccessToken: accessToken,
	}

	c.Disk = &DiskService{client: c}
	c.Resources = &ResourcesService{client: c}

	return c
}

func (c *Client) NewRequest(method, urlStr string, body interface{}) (*http.Request, error) {
	u, err := url.Parse(urlStr)
	if err != nil {
		return nil, err
	}

	apiPath := path.Join("v"+apiVersion, u.Path)

	rel := &url.URL{
		Path:     apiPath,
		RawQuery: u.RawQuery,
	}
	full := c.BaseURL.ResolveReference(rel)

	var buf io.ReadWriter
	if body != nil {
		buf = new(bytes.Buffer)
		if err := json.NewEncoder(buf).Encode(body); err != nil {
			return nil, err
		}
	}

	req, err := http.NewRequest(method, full.String(), buf)
	if err != nil {
		return nil, err
	}

	req.Header.Set("Authorization", "OAuth "+c.AccessToken)
	req.Header.Set("Accept", "application/json")

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	return req, nil
}

func (c *Client) Do(ctx context.Context, req *http.Request, v interface{}) (*http.Response, error) {
	req = req.WithContext(ctx)

	resp, err := c.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}

	if err = checkResponse(resp); err != nil {
		return resp, err
	}

	if v == nil {
		return resp, nil
	}

	if w, ok := v.(io.Writer); ok {
		_, err = io.Copy(w, resp.Body)
		defer resp.Body.Close()
		return resp, err
	}

	defer resp.Body.Close()
	err = json.NewDecoder(resp.Body).Decode(v)
	if err == io.EOF {
		return resp, nil
	}

	return resp, err
}

func checkResponse(r *http.Response) error {
	if r.StatusCode >= 400 {
		apiErr := new(APIError)
		_ = json.NewDecoder(r.Body).Decode(apiErr)
		return apiErr
	}
	return nil
}
