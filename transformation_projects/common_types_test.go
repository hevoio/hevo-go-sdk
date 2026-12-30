package transformationprojects_test

import (
	"testing"

	testutils "github.com/hevoio/hevo-go-sdk/test_utils"
	transformationprojects "github.com/hevoio/hevo-go-sdk/transformation_projects"
)

const projectJSON = `{
	"id": 3,
	"name": "Analytics",
	"repo_url": "https://github.com/acme/dbt-analytics",
	"repo_name": "acme/dbt-analytics",
	"project_subdirectory": "dbt",
	"git_provider": "github",
	"git_account_id": 11,
	"created_at": 1760000000000,
	"created_by": 501
}`

func projectResponse(code string) string {
	return `{"code": "` + code + `", "data": ` + projectJSON + `}`
}

func assertProject(t *testing.T, p transformationprojects.Project) {
	t.Helper()

	testutils.AssertEqual(t, p, transformationprojects.Project{
		ID:                  3,
		Name:                "Analytics",
		RepoURL:             "https://github.com/acme/dbt-analytics",
		RepoName:            "acme/dbt-analytics",
		ProjectSubdirectory: "dbt",
		GitProvider:         "github",
		GitAccountID:        11,
		CreatedAt:           1760000000000,
		CreatedBy:           501,
	})
}
