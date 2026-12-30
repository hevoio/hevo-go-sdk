package git

import (
	"context"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// CreateGitSSHKeyService creates an SSH key for one Git Clone project. The key is deleted with
// the project that uses it; there is no call to delete it.
type CreateGitSSHKeyService struct {
	httputils.HTTPService
}

// Do creates the key.
func (s *CreateGitSSHKeyService) Do(ctx context.Context) (GitSSHKeyResponse, error) {
	var response GitSSHKeyResponse

	err := s.HTTPService.Do(ctx, http.MethodPost, gitSSHKeysPath, nil, nil, &response)

	return response, err
}
