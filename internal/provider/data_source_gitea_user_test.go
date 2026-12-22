package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

func TestAccDataSourceGiteaUser_basic(t *testing.T) {
	resource.Test(t, resource.TestCase{
		PreCheck:                 func() { testAccPreCheck(t) },
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: testAccDataGiteaUserConfigUsername(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"data.gitea_user.foo",
						tfjsonpath.New("username"),
						knownvalue.StringExact("test01"),
					),
				},
			},
			{
				Config: testAccDataGiteaUserConfigUsername(),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"data.gitea_user.self",
						tfjsonpath.New("username"),
						knownvalue.StringExact("test01"),
					),
				},
			},
		},
	})
}

func testAccDataGiteaUserConfigUsername() string {
	return `
data "gitea_user" "foo" {
  username = "test01"
}
data "gitea_user" "self" {
}
`
}
