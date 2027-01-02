terraform {
  required_version = ">= 1.14.0"

  backend "gcs" {
    prefix = "work-repository-additions"
  }

  required_providers {
    github = {
      source  = "integrations/github"
      version = "= 6.11.1"
    }
  }
}

locals {
  names = jsondecode(file("${path.module}/repositories.json"))
  repositories = {
    for name in tolist(local.names) : "repo_${substr(sha256(lower(name)), 0, 8)}" => name
  }
}

module "repository" {
  source   = "../modules/repository"
  for_each = local.repositories

  name = each.value
}

module "governance" {
  source   = "../modules/governance"
  for_each = local.repositories

  repository_name = module.repository[each.key].name
}
