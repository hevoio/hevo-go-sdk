package git_test

import (
	"net/http"
	"testing"

	"github.com/hevoio/hevo-go-sdk"
	"github.com/hevoio/hevo-go-sdk/git"
	testutils "github.com/hevoio/hevo-go-sdk/test_utils"
	"github.com/hevoio/hevo-go-sdk/tests/mock"
)

const keyResponse = `{"code": "Success", "message": "SSH key created.", "data": {"id": 203,
	"public_key": "ssh-ed25519 AAAAC3Nza hevo", "fingerprint": "SHA256:abc"}}`

func TestListGitAccountsMock(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	mockClient.When(http.MethodGet, "/api/v2/transformer/git-accounts").ThenReply(http.StatusOK,
		`{"code": "Success", "data": [{"id": 94428295, "name": "acme", "account_type": "ORGANIZATION",
			"git_provider": "github"}], "next_cursor": null, "has_more": false}`)

	response, err := client.ListGitAccounts().Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	testutils.AssertEqual(t, response.Data, []git.GitAccount{
		{ID: 94428295, Name: "acme", AccountType: "ORGANIZATION", GitProvider: "github"},
	})
}

func TestCreateAndGetGitSSHKeyMock(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	created := mockClient.When(http.MethodPost, "/api/v2/transformer/git-ssh-keys").ThenCall(
		func(req *http.Request) (*http.Response, error) {
			if req.Body != nil && req.Body != http.NoBody {
				t.Error("create sends no body")
			}

			return mock.NewResponse(req, http.StatusOK, keyResponse), nil
		})
	mockClient.When(http.MethodGet, "/api/v2/transformer/git-ssh-keys/203").ThenReply(http.StatusOK, keyResponse)

	response, err := client.CreateGitSSHKey().Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	want := git.GitSSHKey{ID: 203, PublicKey: "ssh-ed25519 AAAAC3Nza hevo", Fingerprint: "SHA256:abc"}
	testutils.AssertEqual(t, response.Data, want)
	testutils.AssertEqual(t, created.Interactions, 1)

	got, err := client.GetGitSSHKey().KeyID(203).Do(t.Context())
	if err != nil {
		t.Fatal(err)
	}

	testutils.AssertEqual(t, got.Data, want)
}

func TestGetGitSSHKeyNotFound(t *testing.T) {
	t.Parallel()

	client, mockClient := testutils.CreateTestClient()
	mockClient.When(http.MethodGet, "/api/v2/transformer/git-ssh-keys/203").ThenReply(http.StatusNotFound,
		`{"code": "RESOURCE_NOT_FOUND", "message": "No SSH key with ID 203 exists in your team."}`)

	if _, err := client.GetGitSSHKey().KeyID(203).Do(t.Context()); !hevo.IsNotFound(err) {
		t.Fatalf("err = %v, want a 404", err)
	}

	if _, err := client.GetGitSSHKey().Do(t.Context()); err == nil {
		t.Fatal("want an error without a key id")
	}
}
