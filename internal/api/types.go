package api

// DeployRequest corresponds to the JSON structure
// of the request body used to deploy an app.
type DeployRequest struct {
	URL string `json:"url"`
}

// DeployResponse corresponds to the JSON structure
// of the response body when deploying an app.
type DeployResponse struct {
	ID  string `json:"id"`
	URL string `json:"url"`
}
