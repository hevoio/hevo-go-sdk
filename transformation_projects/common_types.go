// Package transformationprojects manages Transformation projects: a dbt project in a Git repository.
package transformationprojects

import (
	"fmt"

	"github.com/hevoio/hevo-go-sdk/common"
)

// Git providers a project can use.
const (
	// GitProviderGitHub reads the repository through the Hevo GitHub App.
	GitProviderGitHub = "github"
	// GitProviderGitClone clones the repository over SSH with a key from CreateGitSSHKey.
	GitProviderGitClone = "git_clone"
)

// Project is one Transformation project. Ids are sequence ids; timestamps are epoch millis.
type Project struct {
	ID                  int64  `json:"id"`
	Name                string `json:"name"`
	RepoURL             string `json:"repo_url"`
	RepoName            string `json:"repo_name"`
	ProjectSubdirectory string `json:"project_subdirectory"`
	GitProvider         string `json:"git_provider"`
	GitAccountID        int64  `json:"git_account_id"`
	CreatedAt           int64  `json:"created_at"`
	CreatedBy           int64  `json:"created_by"`
}

// ProjectResponse is the response of create, details, update and delete.
type ProjectResponse struct {
	common.CommonResponse
	Data Project `json:"data"`
}

// ProjectsListResponse is one page of projects.
type ProjectsListResponse struct {
	common.CommonResponse
	common.ListResponse
	Data []Project `json:"data"`
}

type projectCreateRequest struct {
	ProjectName         *string `json:"project_name,omitempty"`
	AccountID           *int64  `json:"account_id,omitempty"`
	GitProvider         *string `json:"git_provider,omitempty"`
	RepoURL             *string `json:"repo_url,omitempty"`
	ProjectSubdirectory *string `json:"project_subdirectory,omitempty"`
}

type projectUpdateRequest struct {
	ProjectName         *string `json:"project_name,omitempty"`
	ProjectSubdirectory *string `json:"project_subdirectory,omitempty"`
}

const projectsPath = "/api/v2/transformer/projects"

func projectPath(projectID int64) string {
	return fmt.Sprintf("%s/%d", projectsPath, projectID)
}
