package transformationruns

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// GetTransformationRunArtifactURLService returns a short-lived link to download one artifact.
type GetTransformationRunArtifactURLService struct {
	httputils.HTTPService

	runID *string
	path  *string
}

// RunID sets the run.
func (s *GetTransformationRunArtifactURLService) RunID(value string) *GetTransformationRunArtifactURLService {
	s.runID = &value

	return s
}

// Path sets the artifact's path, from ListTransformationRunArtifacts.
func (s *GetTransformationRunArtifactURLService) Path(value string) *GetTransformationRunArtifactURLService {
	s.path = &value

	return s
}

// Do sends the request.
func (s *GetTransformationRunArtifactURLService) Do(ctx context.Context) (ArtifactURLResponse, error) {
	var response ArtifactURLResponse

	if s.runID == nil {
		return response, errors.New("hevo: missing required runID")
	}

	req := &artifactDownloadRequest{Path: s.path}
	err := s.HTTPService.Do(ctx, http.MethodPost, runPath(*s.runID, "/artifacts/download"), req, nil, &response)

	return response, err
}
