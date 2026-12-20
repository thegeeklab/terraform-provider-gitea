package provider

import (
	"os"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/providerserver"
	"github.com/hashicorp/terraform-plugin-go/tfprotov6"
)

var testAccProtoV6ProviderFactories = map[string]func() (tfprotov6.ProviderServer, error){
	"gitea": providerserver.NewProtocol6WithError(New("test")()),
}

func testAccPreCheck(t *testing.T) {
	t.Helper()

	if os.Getenv("TF_ACC") == "" {
		t.Skip("Acceptance tests skipped unless env 'TF_ACC' set")
	}

	if v := os.Getenv("GITEA_TOKEN"); v == "" && os.Getenv("GITEA_USERNAME") == "" {
		t.Fatal("GITEA_TOKEN or GITEA_USERNAME must be set for acceptance tests")
	}
	if v := os.Getenv("GITEA_BASE_URL"); v == "" {
		t.Fatal("GITEA_BASE_URL must be set for acceptance tests")
	}
}
