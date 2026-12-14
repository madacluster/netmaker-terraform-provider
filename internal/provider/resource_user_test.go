package provider

import (
	"fmt"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-sdk/v2/helper/resource"
	"github.com/hashicorp/terraform-plugin-sdk/v2/terraform"
	"github.com/madacluster/netmaker-terraform-provider/helper"
)

func TestAccResourceUser(t *testing.T) {
	// t.Skip("resource not yet implemented, remove this once you add your own code")

	resource.UnitTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceAdminUser,
				Check: resource.ComposeTestCheckFunc(
					resource.TestMatchResourceAttr(
						"netmaker_user.foo", "username", regexp.MustCompile("^netmakertes")),
					resource.TestCheckResourceAttr("netmaker_user.foo", "networks.0", "netmakertes"),
				),
			},
		},
	})
}

const testAccResourceAdminUser = `
provider "netmaker" {
	username = "admin"
	password = "mx4S6JsSg7JWcZ"
	host 	 = "http://localhost:8081"
}
resource "netmaker_network" "foo" {
	netid = "netmakertes"
	addressrange = "10.100.10.0/24"
  }
resource "netmaker_user" "foo" {
  username = "netmakertes"
  password = "netmaker"
  networks = ["netmakertes"]
}
`

func TestAccResourceUserUpdate(t *testing.T) {
	resource.UnitTest(t, resource.TestCase{
		PreCheck:          func() { testAccPreCheck(t) },
		ProviderFactories: providerFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccResourceUserConfig("oldpassword", "usernetone"),
				Check:  testAccCheckUserCanSignIn("oldpassword"),
			},
			{
				// Change only the password.
				Config: testAccResourceUserConfig("newpassword", "usernetone"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckUserCanSignIn("newpassword"),
					resource.TestCheckResourceAttr("netmaker_user.foo", "networks.0", "usernetone"),
				),
			},
			{
				// Change only the networks.
				Config: testAccResourceUserConfig("newpassword", "usernettwo"),
				Check: resource.ComposeTestCheckFunc(
					testAccCheckUserCanSignIn("newpassword"),
					resource.TestCheckResourceAttr("netmaker_user.foo", "networks.#", "1"),
					resource.TestCheckResourceAttr("netmaker_user.foo", "networks.0", "usernettwo"),
				),
			},
		},
	})
}

func testAccCheckUserCanSignIn(password string) resource.TestCheckFunc {
	return func(*terraform.State) error {
		username := "updateuser"
		if _, err := helper.NewClient(&host, &username, &password); err != nil {
			return fmt.Errorf("%s cannot sign in with the configured password: %w", username, err)
		}
		return nil
	}
}

func testAccResourceUserConfig(password, network string) string {
	return fmt.Sprintf(`
provider "netmaker" {
	username = "admin"
	password = "mx4S6JsSg7JWcZ"
	host     = "http://localhost:8081"
}
resource "netmaker_user" "foo" {
	username = "updateuser"
	password = %q
	networks = [%q]
}
`, password, network)
}
