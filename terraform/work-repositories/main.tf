provider "onepassword" {
  account = var.onepassword_account
}

module "repository" {
  source   = "../modules/repository"
  for_each = local.repositories

  name     = each.value.name
  archived = try(each.value.archived, false)
}

module "github_actions_credentials" {
  source   = "../modules/github_actions_credentials"
  for_each = local.repositories

  repository_name   = module.repository[each.key].name
  github_app_tokens = try(each.value.github_app_tokens, {})
  pat_tokens        = try(each.value.pat_tokens, {})
}

module "governance_rulesets" {
  source   = "../modules/governance"
  for_each = local.repositories

  depends_on = [module.repository]

  repository_name = each.value.name
  enable_codeql   = try(each.value.codeql, null) != null || try(each.value.require_codeql, false)
}
