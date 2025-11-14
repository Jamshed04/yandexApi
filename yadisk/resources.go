package yadisk

import (
	"fmt"
	"golang.org/x/net/context"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
)

type Resource struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Path     string `json:"path"`
	Size     uint64 `json:"size"`
	MimeType string `json:"mime_type"`
	MD5      string `json:"md5"`
}

type UploadLink struct {
	OperationID string `json:"operation_id"`
	Href        string `json:"href"`
	Method      string `json:"method"`
	Templated   bool   `json:"templated"`
}

type DownloadLink struct {
	Href      string `json:"href"`
	Method    string `json:"method"`
	Templated bool   `json:"templated"`
}

type PublishLink struct {
	Href      string `json:"href"`
	Method    string `json:"method"`
	Templated bool   `json:"templated"`
}

type ResourcesService service

func (s *ResourcesService) GetUploadLink(ctx context.Context, diskPath string, overwrite bool) (*UploadLink, error) {
	q := url.Values{}
	q.Set("path", diskPath)
	q.Set("overwrite", fmt.Sprintf("%t", overwrite))

	req, err := s.client.NewRequest("GET", "disk/resources/upload?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}

	link := new(UploadLink)
	_, err = s.client.Do(ctx, req, link)
	if err != nil {
		return nil, err
	}

	if strings.ToUpper(link.Method) != "PUT" || link.Href == "" {
		return nil, fmt.Errorf("invalid upload link: method=%s href=%s", link.Method, link.Href)
	}

	return link, nil
}

func (s *ResourcesService) UploadLocalFile(ctx context.Context, localPath, diskPath string, overwrite bool) (*http.Response, error) {
	link, err := s.GetUploadLink(ctx, path.Join(diskPath), overwrite)
	if err != nil {
		return nil, err
	}

	file, err := os.Open(localPath)
	if err != nil {
		return nil, fmt.Errorf("open local file: %w", err)
	}
	defer file.Close()

	req, err := http.NewRequest("PUT", link.Href, file)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/octet-stream")

	resp, err := s.client.HTTPClient.Do(req)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusCreated && resp.StatusCode != http.StatusAccepted {
		body, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		return resp, fmt.Errorf("upload failed %d: %s", resp.StatusCode, string(body))
	}

	return resp, nil
}

func (s *ResourcesService) GetDownloadLink(ctx context.Context, diskPath string) (*DownloadLink, error) {
	q := url.Values{}
	q.Set("path", diskPath)

	req, err := s.client.NewRequest("GET", "disk/resources/download?"+q.Encode(), nil)
	if err != nil {
		return nil, err
	}

	link := new(DownloadLink)
	_, err = s.client.Do(ctx, req, link)
	if err != nil {
		return nil, err
	}

	if link.Href == "" || strings.ToUpper(link.Method) != "GET" {
		return nil, fmt.Errorf("invalid download link: method=%s href=%s", link.Method, link.Href)
	}

	return link, nil
}

func (s *ResourcesService) DownloadFile(ctx context.Context, diskPath, localPath string) error {
	outFile, err := os.Create(localPath)
	if err != nil {
		return fmt.Errorf("cannot create local file: %w", err)
	}
	defer outFile.Close()

	return s.downloadToWriter(ctx, diskPath, outFile)
}

func (s *ResourcesService) DownloadToWriter(ctx context.Context, diskPath string, w io.Writer) error {
	return s.downloadToWriter(ctx, diskPath, w)
}

func (s *ResourcesService) downloadToWriter(ctx context.Context, diskPath string, w io.Writer) error {
	link, err := s.GetDownloadLink(ctx, diskPath)
	if err != nil {
		return err
	}

	req, err := http.NewRequest("GET", link.Href, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "OAuth "+s.client.AccessToken)

	resp, err := s.client.HTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("download failed %d: %s", resp.StatusCode, string(body))
	}

	_, err = io.Copy(w, resp.Body)
	return err
}

func (s *ResourcesService) Publish(ctx context.Context, diskPath string) (string, error) {
	q := url.Values{}
	q.Set("path", diskPath)

	req, err := s.client.NewRequest("PUT", "disk/resources/publish?"+q.Encode(), nil)
	if err != nil {
		return "", fmt.Errorf("failed to build publish request: %w", err)
	}

	var pl PublishLink
	_, err = s.client.Do(ctx, req, &pl)
	if err != nil {
		return "", err
	}

	return s.GetPublicURL(ctx, diskPath)
}

func (s *ResourcesService) GetPublicURL(ctx context.Context, diskPath string) (string, error) {
	q := url.Values{}
	q.Set("path", diskPath)

	req, err := s.client.NewRequest("GET", "disk/resources?"+q.Encode(), nil)
	if err != nil {
		return "", err
	}

	var meta struct {
		PublicURL string `json:"public_url"`
	}

	_, err = s.client.Do(ctx, req, &meta)
	if err != nil {
		return "", err
	}

	if meta.PublicURL == "" {
		return "", fmt.Errorf("public_url not found; resource is not published")
	}

	return meta.PublicURL, nil
}
