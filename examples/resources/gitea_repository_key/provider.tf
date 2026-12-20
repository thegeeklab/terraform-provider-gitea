terraform {
  required_providers {
    gitea = {
      source = "thegeeklab/gitea"
    }
    tls = {
      source  = "hashicorp/tls"
      version = "4.0.4"
    }
  }
}
