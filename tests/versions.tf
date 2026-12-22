terraform {
  required_providers {
    gitea = {
      source  = "thegeeklab/gitea"
    }
  }
  required_version = ">= 1.11"
}

provider "gitea" {
  base_url = "http://localhost:3000"
  username = "gitea_admin"
  password = "gitea_admin"
  insecure = true
}
