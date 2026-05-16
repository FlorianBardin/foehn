package api

import (
	"net/http"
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
