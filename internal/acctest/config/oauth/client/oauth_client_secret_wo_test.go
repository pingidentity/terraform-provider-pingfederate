// Copyright © 2026 Ping Identity Corporation

package oauthclient_test

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
	"github.com/hashicorp/terraform-plugin-testing/compare"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
	"github.com/hashicorp/terraform-plugin-testing/tfversion"
	"github.com/pingidentity/terraform-provider-pingfederate/internal/acctest"
	"github.com/pingidentity/terraform-provider-pingfederate/internal/provider"
)

const oauthClientSecretWoId = "myOauthClientSecretWo"

func TestAccOauthClient_SecretWriteOnly(t *testing.T) {
	// The encrypted secret must stay the same when an unrelated attribute changes,
	// and must change when client_secret_wo_version changes
	encryptedSecretUnchanged := statecheck.CompareValue(compare.ValuesSame())
	encryptedSecretRotated := statecheck.CompareValue(compare.ValuesDiffer())
	encryptedSecretPath := tfjsonpath.New("client_auth").AtMapKey("encrypted_secret")

	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_11_0),
		},
		PreCheck: func() { acctest.ConfigurationPreCheck(t) },
		ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){
			"pingfederate": providerserver.NewProtocol6WithError(provider.NewTestProvider()),
		},
		CheckDestroy: oauthClientSecretWo_CheckDestroy,
		Steps: []resource.TestStep{
			{
				// Create with a write-only secret
				Config: oauthClientSecretWo_HCL("firstSecret1", 1, "first"),
				Check:  oauthClientSecretWo_CheckState(1),
				ConfigStateChecks: []statecheck.StateCheck{
					encryptedSecretUnchanged.AddStateValue("pingfederate_oauth_client.example", encryptedSecretPath),
				},
			},
			{
				// Change an unrelated attribute: the secret must be kept
				Config: oauthClientSecretWo_HCL("firstSecret1", 1, "second"),
				Check:  oauthClientSecretWo_CheckState(1),
				ConfigStateChecks: []statecheck.StateCheck{
					encryptedSecretUnchanged.AddStateValue("pingfederate_oauth_client.example", encryptedSecretPath),
					encryptedSecretRotated.AddStateValue("pingfederate_oauth_client.example", encryptedSecretPath),
				},
			},
			{
				// A changed secret value alone, without a version bump, must not produce a plan
				Config:   oauthClientSecretWo_HCL("ignoredSecret2", 1, "second"),
				PlanOnly: true,
			},
			{
				// Bump the version: the new secret must be sent
				Config: oauthClientSecretWo_HCL("rotatedSecret3", 2, "second"),
				Check:  oauthClientSecretWo_CheckState(2),
				ConfigStateChecks: []statecheck.StateCheck{
					encryptedSecretRotated.AddStateValue("pingfederate_oauth_client.example", encryptedSecretPath),
				},
			},
		},
	})
}

func TestAccOauthClient_SecretWriteOnlyMigration(t *testing.T) {
	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_11_0),
		},
		PreCheck: func() { acctest.ConfigurationPreCheck(t) },
		ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){
			"pingfederate": providerserver.NewProtocol6WithError(provider.NewTestProvider()),
		},
		CheckDestroy: oauthClientSecretWo_CheckDestroy,
		Steps: []resource.TestStep{
			{
				// Start with the plaintext secret attribute
				Config: fmt.Sprintf(`
resource "pingfederate_oauth_client" "example" {
  client_id   = "%s"
  grant_types = ["CLIENT_CREDENTIALS"]
  name        = "myclient"
  client_auth = {
    type   = "SECRET"
    secret = "plaintextSecret1"
  }
}
`, oauthClientSecretWoId),
				Check: resource.TestCheckResourceAttr("pingfederate_oauth_client.example", "client_auth.secret", "plaintextSecret1"),
			},
			{
				// Switch to the write-only secret: the plaintext secret must be removed from state
				Config: oauthClientSecretWo_HCL("writeOnlySecret2", 1, "first"),
				Check:  oauthClientSecretWo_CheckState(1),
			},
		},
	})
}

func TestAccOauthClient_SecretWriteOnlyValidation(t *testing.T) {
	resource.Test(t, resource.TestCase{
		TerraformVersionChecks: []tfversion.TerraformVersionCheck{
			tfversion.SkipBelow(tfversion.Version1_11_0),
		},
		PreCheck: func() { acctest.ConfigurationPreCheck(t) },
		ProtoV6ProviderFactories: map[string]func() (tfprotov6.ProviderServer, error){
			"pingfederate": providerserver.NewProtocol6WithError(provider.NewTestProvider()),
		},
		Steps: []resource.TestStep{
			{
				// Write-only secret together with the plaintext secret
				Config: oauthClientSecretWo_InvalidHCL(`
  client_auth = {
    type   = "SECRET"
    secret = "plaintextSecret1"
  }
  client_secret_wo         = "writeOnlySecret1"
  client_secret_wo_version = 1`),
				ExpectError: regexp.MustCompile("client_secret_wo cannot be configured together with client_auth.secret"),
			},
			{
				// Write-only secret with a client_auth type other than SECRET
				Config: oauthClientSecretWo_InvalidHCL(`
  client_auth = {
    type                   = "CERTIFICATE"
    client_cert_issuer_dn  = "CN=issuer"
    client_cert_subject_dn = "CN=subject"
  }
  client_secret_wo         = "writeOnlySecret1"
  client_secret_wo_version = 1`),
				ExpectError: regexp.MustCompile("client_secret_wo can only be configured when client_auth.type is"),
			},
			{
				// Write-only secret without a version
				Config: oauthClientSecretWo_InvalidHCL(`
  client_auth = {
    type = "SECRET"
  }
  client_secret_wo = "writeOnlySecret1"`),
				ExpectError: regexp.MustCompile(`client_secret_wo_version`),
			},
		},
	})
}

func oauthClientSecretWo_InvalidHCL(clientAuth string) string {
	return fmt.Sprintf(`
resource "pingfederate_oauth_client" "example" {
  client_id   = "%s"
  grant_types = ["CLIENT_CREDENTIALS"]
  name        = "myclient"
%s
}
`, oauthClientSecretWoId, clientAuth)
}

func oauthClientSecretWo_HCL(secret string, version int, description string) string {
	return fmt.Sprintf(`
resource "pingfederate_oauth_client" "example" {
  client_id   = "%s"
  grant_types = ["CLIENT_CREDENTIALS"]
  name        = "myclient"
  description = "%s"
  client_auth = {
    type = "SECRET"
  }
  client_secret_wo         = "%s"
  client_secret_wo_version = %d
}
`, oauthClientSecretWoId, description, secret, version)
}

func oauthClientSecretWo_CheckState(version int) resource.TestCheckFunc {
	return resource.ComposeTestCheckFunc(
		resource.TestCheckNoResourceAttr("pingfederate_oauth_client.example", "client_secret_wo"),
		resource.TestCheckNoResourceAttr("pingfederate_oauth_client.example", "client_auth.secret"),
		resource.TestCheckResourceAttrSet("pingfederate_oauth_client.example", "client_auth.encrypted_secret"),
		resource.TestCheckResourceAttr("pingfederate_oauth_client.example", "client_secret_wo_version", fmt.Sprintf("%d", version)),
	)
}

// Test that any objects created by the test are destroyed
func oauthClientSecretWo_CheckDestroy(s *terraform.State) error {
	testClient := acctest.TestClient()
	_, err := testClient.OauthClientsAPI.DeleteOauthClient(acctest.TestBasicAuthContext(), oauthClientSecretWoId).Execute()
	if err == nil {
		return fmt.Errorf("oauth_client still exists after tests. Expected it to be destroyed")
	}
	return nil
}
