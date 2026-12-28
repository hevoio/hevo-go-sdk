package transformationprojects

import (
	"context"
	"net/http"

	httputils "github.com/hevoio/hevo-go-sdk/http_utils"
)

// CreateTransformationProjectService links a Git repository as a new project.
type CreateTransformationProjectService struct {
	httputils.HTTPService

	projectName         *string
	accountID           *int64
	gitProvider         *string
	repoURL             *string
	projectSubdirectory *string
}

// ProjectName sets the project's name, unique within the team.
func (s *CreateTransformationProjectService) ProjectName(value string) *CreateTransformationProjectService {
	s.projectName = &value

	return s
}

// AccountID sets the GitHub account from ListGitAccounts, or the SSH key from CreateGitSSHKey.
func (s *CreateTransformationProjectService) AccountID(value int64) *CreateTransformationProjectService {
	s.accountID = &value

	return s
}

// GitProvider sets GitProviderGitHub or GitProviderGitClone.
func (s *CreateTransformationProjectService) GitProvider(value string) *CreateTransformationProjectService {
	s.gitProvider = &value

	return s
}

// RepoURL sets the repository: an https://github.com URL, or an SSH URL for Git Clone.
func (s *CreateTransformationProjectService) RepoURL(value string) *CreateTransformationProjectService {
	s.repoURL = &value

	return s
}

// ProjectSubdirectory sets the folder of the repository that holds dbt_project.yml.
func (s *CreateTransformationProjectService) ProjectSubdirectory(value string) *CreateTransformationProjectService {
	s.projectSubdirectory = &value

	return s
}

// Do creates the project.
func (s *CreateTransformationProjectService) Do(ctx context.Context) (ProjectResponse, error) {
	var response ProjectResponse

	req := &projectCreateRequest{
		ProjectName:         s.projectName,
		AccountID:           s.accountID,
		GitProvider:         s.gitProvider,
		RepoURL:             s.repoURL,
		ProjectSubdirectory: s.projectSubdirectory,
	}
	err := s.HTTPService.Do(ctx, http.MethodPost, projectsPath, req, nil, &response)

	return response, err
}
