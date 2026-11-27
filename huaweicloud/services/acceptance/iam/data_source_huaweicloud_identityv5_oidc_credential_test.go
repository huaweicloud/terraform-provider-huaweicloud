package iam

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"

	"github.com/huaweicloud/terraform-provider-huaweicloud/huaweicloud/services/acceptance"
)

// The agency URN is used for both the OIDC and SAML credential tests.
func testAccV5AgencyCredentialPreCheck(t *testing.T) {
	acceptance.TestAccPreCheck(t)
	acceptance.TestAccPreCheckIAMV5(t)
	if os.Getenv("HW_AGENCY_URN") == "" {
		t.Skip("This test requires HW_AGENCY_URN to be set (the URN of a trust agency whose trust principal is an identity provider).")
	}
}

// TestAccV5OidcCredential_basic tests the OIDC agency credential data source.
// The ID token must be issued by an OIDC identity provider already registered in IAM,
// and the audience of the token should match the registered client ID.
func TestAccV5OidcCredential_basic(t *testing.T) {
	rName := "data.huaweicloud_identityv5_oidc_credential.test"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccV5AgencyCredentialPreCheck(t)
			if os.Getenv("HW_OIDC_ID_TOKEN") == "" {
				t.Skip("This test requires HW_OIDC_ID_TOKEN to be set (the ID token issued by the OIDC identity provider).")
			}
		},
		ProviderFactories: acceptance.TestAccProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccV5OidcCredential_basic(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(rName, "credentials.0.access_key_id"),
					resource.TestCheckResourceAttrSet(rName, "credentials.0.secret_access_key"),
					resource.TestCheckResourceAttrSet(rName, "credentials.0.security_token"),
					resource.TestCheckResourceAttrSet(rName, "credentials.0.expiration"),
					resource.TestCheckResourceAttrSet(rName, "assumed_agency.0.urn"),
				),
			},
		},
	})
}

func testAccV5OidcCredential_basic() string {
	return fmt.Sprintf(`
data "huaweicloud_identityv5_oidc_credential" "test" {
  id_token            = "%s"
  agency_urn          = "%s"
  agency_session_name = "terraform-acc-test"
}
`, os.Getenv("HW_OIDC_ID_TOKEN"), os.Getenv("HW_AGENCY_URN"))
}
