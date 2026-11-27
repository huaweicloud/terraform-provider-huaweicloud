package iam

import (
	"fmt"
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"

	"github.com/huaweicloud/terraform-provider-huaweicloud/huaweicloud/services/acceptance"
)

// TestAccV5SamlCredential_basic tests the SAML agency credential data source.
// The SAML assertion must be a base64 encoded response issued by the SAML identity provider.
func TestAccV5SamlCredential_basic(t *testing.T) {
	rName := "data.huaweicloud_identityv5_saml_credential.test"

	resource.ParallelTest(t, resource.TestCase{
		PreCheck: func() {
			testAccV5AgencyCredentialPreCheck(t)
			if os.Getenv("HW_SAML_ASSERTION") == "" {
				t.Skip("This test requires HW_SAML_ASSERTION to be set (the base64 encoded SAML authentication response).")
			}
			if os.Getenv("HW_SAML_PROVIDER_URN") == "" {
				t.Skip("This test requires HW_SAML_PROVIDER_URN to be set (the URN of the SAML identity provider).")
			}
		},
		ProviderFactories: acceptance.TestAccProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccV5SamlCredential_basic(),
				Check: resource.ComposeTestCheckFunc(
					resource.TestCheckResourceAttrSet(rName, "credentials.0.access_key_id"),
					resource.TestCheckResourceAttrSet(rName, "credentials.0.secret_access_key"),
					resource.TestCheckResourceAttrSet(rName, "credentials.0.security_token"),
					resource.TestCheckResourceAttrSet(rName, "credentials.0.expiration"),
					resource.TestCheckResourceAttrSet(rName, "assumed_agency.0.urn"),
					resource.TestCheckResourceAttrSet(rName, "subject"),
				),
			},
		},
	})
}

func testAccV5SamlCredential_basic() string {
	return fmt.Sprintf(`
data "huaweicloud_identityv5_saml_credential" "test" {
  saml_assertion = "%s"
  agency_urn     = "%s"
  provider_urn   = "%s"
}
`, os.Getenv("HW_SAML_ASSERTION"), os.Getenv("HW_AGENCY_URN"), os.Getenv("HW_SAML_PROVIDER_URN"))
}
