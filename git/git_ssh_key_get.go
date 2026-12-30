package git

import (
	"context"
	"errors"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// GetGitSSHKeyService reads one SSH key.
type GetGitSSHKeyService struct {
	httputils.HTTPService

	keyID *int64
}

// KeyID sets the key.
func (s *GetGitSSHKeyService) KeyID(value int64) *GetGitSSHKeyService {
	s.keyID = &value

	return s
}

// Do sends the request.
func (s *GetGitSSHKeyService) Do(ctx context.Context) (GitSSHKeyResponse, error) {
	var response GitSSHKeyResponse

	if s.keyID == nil {
		return response, errors.New("hevo: missing required keyID")
	}

	err := s.HTTPService.Do(ctx, http.MethodGet, gitSSHKeyPath(*s.keyID), nil, nil, &response)

	return response, err
}
