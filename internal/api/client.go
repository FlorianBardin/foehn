package api

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

type DaemonClient struct {
	Client    *http.Client
	DaemonURL string
}

func NewDaemonClient(daemonURL string) *DaemonClient {
	return &DaemonClient{
		DaemonURL: daemonURL,
		Client:    &http.Client{},
	}
}

func (c *DaemonClient) Deploy(ctx context.Context, repoURL string) (deployResponse DeployResponse, err error) {
	requestBody := DeployRequest{
		URL: repoURL,
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return DeployResponse{}, err
	}

	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodPost,
		c.DaemonURL+"/api/v1/apps",
		bytes.NewBuffer(jsonBody),
	)
	if err != nil {
		return DeployResponse{}, err
	}

	request.Header.Set("Content-Type", "application/json")

	response, err := c.Client.Do(request)
	if err != nil {
		return DeployResponse{}, err
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		return DeployResponse{}, err
	}

	if response.StatusCode < 200 || response.StatusCode > 299 {
		return DeployResponse{}, fmt.Errorf("%s: %s", response.Status, responseBody)
	}

	deployResponse = DeployResponse{}

	err = json.Unmarshal(responseBody, &deployResponse)
	if err != nil {
		return DeployResponse{}, err
	}

	return deployResponse, nil
}

func (c *DaemonClient) Remove(ctx context.Context, id string) error {
	request, err := http.NewRequestWithContext(
		ctx,
		http.MethodDelete,
		c.DaemonURL+"/api/v1/apps/"+url.PathEscape(id),
		nil,
	)
	if err != nil {
		return err
	}

	response, err := c.Client.Do(request)
	if err != nil {
		return err
	}
	defer response.Body.Close()

	responseBody, err := io.ReadAll(response.Body)
	if err != nil {
		return err
	}

	if response.StatusCode < 200 || response.StatusCode > 299 {
		return fmt.Errorf("%s: %s", response.Status, responseBody)
	}

	return nil
}
