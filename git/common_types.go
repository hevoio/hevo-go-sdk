// Package git reads the Git accounts and manages the SSH keys that Transformation projects use to
// reach their repositories.
package git

import (
	"fmt"

	"github.com/hevoio/hevo-go-sdk/common"
)

// GitAccount is a GitHub user or organization where the Hevo GitHub App is installed. Its ID is a
// project's AccountID.
type GitAccount struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	AccountType string `json:"account_type"`
	GitProvider string `json:"git_provider"`
}

// GitAccountsListResponse is one page of Git accounts.
type GitAccountsListResponse struct {
	common.CommonResponse
	common.ListResponse
	Data []GitAccount `json:"data"`
}

// GitSSHKey is a key a Git Clone project reads its repository with. Add PublicKey to the
// repository as a read-only deploy key; the private key never leaves Hevo.
type GitSSHKey struct {
	ID          int64  `json:"id"`
	PublicKey   string `json:"public_key"`
	Fingerprint string `json:"fingerprint"`
}

// GitSSHKeyResponse is the response of an SSH key's create and details.
type GitSSHKeyResponse struct {
	common.CommonResponse
	Data GitSSHKey `json:"data"`
}

const (
	gitAccountsPath = "/api/v2/transformer/git-accounts"
	gitSSHKeysPath  = "/api/v2/transformer/git-ssh-keys"
)

func gitSSHKeyPath(keyID int64) string {
	return fmt.Sprintf("%s/%d", gitSSHKeysPath, keyID)
}
