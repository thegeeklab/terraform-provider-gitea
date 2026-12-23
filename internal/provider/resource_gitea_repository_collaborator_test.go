package provider

import (
	"fmt"
	"os"
	"testing"

	"code.gitea.io/sdk/gitea"
	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/knownvalue"
	"github.com/hashicorp/terraform-plugin-testing/statecheck"
	"github.com/hashicorp/terraform-plugin-testing/terraform"
	"github.com/hashicorp/terraform-plugin-testing/tfjsonpath"
)

const (
	testCollabOwner = "collab_acc_owner"
	testCollabUser  = "collab_acc_user"
	testCollabRepo  = "collab-acc-repo"
)

func TestParseCollaboratorID(t *testing.T) {
	owner, repo, username, err := parseCollaboratorID("alice/demo/bob")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if owner != "alice" || repo != "demo" || username != "bob" {
		t.Fatalf("unexpected parse result: %q/%q/%q", owner, repo, username)
	}

	if _, _, _, err := parseCollaboratorID("invalid"); err == nil {
		t.Fatal("expected error for invalid id")
	}
}

func testAccNewGiteaClient() (*gitea.Client, error) {
	baseURL := os.Getenv("GITEA_BASE_URL")
	token := os.Getenv("GITEA_TOKEN")
	return gitea.NewClient(baseURL, gitea.SetToken(token))
}

func testAccCreateCollaboratorPrerequisites(t *testing.T) {
	t.Helper()

	client, err := testAccNewGiteaClient()
	if err != nil {
		t.Fatalf("failed to create gitea client: %s", err)
	}

	pwd := "Geheim1!"
	changePassword := false

	client.AdminCreateUser(gitea.CreateUserOption{
		LoginName:          testCollabOwner,
		Username:           testCollabOwner,
		Email:              testCollabOwner + "@test.dev",
		Password:           pwd,
		MustChangePassword: &changePassword,
	})

	client.AdminCreateUser(gitea.CreateUserOption{
		LoginName:          testCollabUser,
		Username:           testCollabUser,
		Email:              testCollabUser + "@test.dev",
		Password:           pwd,
		MustChangePassword: &changePassword,
	})

	client.AdminCreateRepo(testCollabOwner, gitea.CreateRepoOption{
		Name:    testCollabRepo,
		Private: true,
	})
}

func testAccCleanupCollaboratorPrerequisites() {
	client, err := testAccNewGiteaClient()
	if err != nil {
		return
	}
	client.DeleteRepo(testCollabOwner, testCollabRepo)
	client.AdminDeleteUser(testCollabUser)
	client.AdminDeleteUser(testCollabOwner)
}

func TestAccGiteaRepositoryCollaborator_basic(t *testing.T) {
	t.Cleanup(testAccCleanupCollaboratorPrerequisites)

	resource.Test(t, resource.TestCase{
		PreCheck: func() {
			testAccPreCheck(t)
			testAccCreateCollaboratorPrerequisites(t)
		},
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		CheckDestroy:             testAccCheckGiteaRepositoryCollaboratorDestroy,
		Steps: []resource.TestStep{
			{
				Config: testAccGiteaRepositoryCollaboratorConfig("read"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"gitea_repository_collaborator.test", tfjsonpath.New("owner"), knownvalue.StringExact(testCollabOwner),
					),
					statecheck.ExpectKnownValue(
						"gitea_repository_collaborator.test", tfjsonpath.New("repo"), knownvalue.StringExact(testCollabRepo),
					),
					statecheck.ExpectKnownValue(
						"gitea_repository_collaborator.test", tfjsonpath.New("username"), knownvalue.StringExact(testCollabUser),
					),
					statecheck.ExpectKnownValue(
						"gitea_repository_collaborator.test", tfjsonpath.New("permission"), knownvalue.StringExact("read"),
					),
				},
			},
			{
				Config: testAccGiteaRepositoryCollaboratorConfig("write"),
				ConfigStateChecks: []statecheck.StateCheck{
					statecheck.ExpectKnownValue(
						"gitea_repository_collaborator.test", tfjsonpath.New("permission"), knownvalue.StringExact("write"),
					),
				},
			},
			{
				ResourceName:      "gitea_repository_collaborator.test",
				ImportState:       true,
				ImportStateVerify: true,
			},
		},
	})
}

func testAccCheckGiteaRepositoryCollaboratorDestroy(s *terraform.State) error {
	client, err := testAccNewGiteaClient()
	if err != nil {
		return err
	}

	for _, rs := range s.RootModule().Resources {
		if rs.Type != "gitea_repository_collaborator" {
			continue
		}

		owner, repo, username, err := parseCollaboratorID(rs.Primary.ID)
		if err != nil {
			return err
		}

		isCollab, _, err := client.IsCollaborator(owner, repo, username)
		if err == nil && isCollab {
			return fmt.Errorf("collaborator %s still exists on %s/%s", username, owner, repo)
		}
	}

	return nil
}

func testAccGiteaRepositoryCollaboratorConfig(permission string) string {
	return fmt.Sprintf(`
resource "gitea_repository_collaborator" "test" {
  owner      = "%s"
  repo       = "%s"
  username   = "%s"
  permission = "%s"
}
`, testCollabOwner, testCollabRepo, testCollabUser, permission)
}
