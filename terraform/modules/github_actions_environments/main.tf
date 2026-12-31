locals {
  credential_environments = {
    for key, env in var.environments : key => env
    if env.private_key_secret_name != null
  }
}

data "onepassword_vault" "this" {
  for_each = local.credential_environments

  name = each.value.vault_name
}

data "onepassword_item" "this" {
  for_each = local.credential_environments

  vault = data.onepassword_vault.this[each.key].uuid
  title = each.value.item_title
}

resource "github_repository_environment" "this" {
  for_each = var.environments

  repository          = var.repository_name
  environment         = each.value.name
  prevent_self_review = each.value.prevent_self_review
  can_admins_bypass   = each.value.can_admins_bypass

  reviewers {
    users = each.value.reviewer_user_ids
  }

  deployment_branch_policy {
    protected_branches     = false
    custom_branch_policies = true
  }
}

resource "github_repository_environment_deployment_policy" "this" {
  for_each = var.environments

  repository     = var.repository_name
  environment    = github_repository_environment.this[each.key].environment
  branch_pattern = each.value.branch
}

locals {
  environment_variables = {
    for item in flatten([
      for env_key, env in var.environments : [
        for variable_name, field_name in env.variables : {
          env_key       = env_key
          variable_name = variable_name
          field_name    = field_name
        }
      ]
    ]) : "${item.env_key}/${item.variable_name}" => item
  }
}

resource "github_actions_environment_variable" "this" {
  for_each = local.environment_variables

  repository    = var.repository_name
  environment   = github_repository_environment.this[each.value.env_key].environment
  variable_name = each.value.variable_name
  value         = data.onepassword_item.this[each.value.env_key].section_map[var.environments[each.value.env_key].variable_section].field_map[each.value.field_name].value

  depends_on = [github_repository_environment_deployment_policy.this]
}

resource "github_actions_environment_secret" "private_key" {
  for_each = local.credential_environments

  repository      = var.repository_name
  environment     = github_repository_environment.this[each.key].environment
  secret_name     = each.value.private_key_secret_name
  plaintext_value = data.onepassword_item.this[each.key].private_key

  depends_on = [github_repository_environment_deployment_policy.this]

  lifecycle {
    precondition {
      condition     = data.onepassword_item.this[each.key].private_key != null && data.onepassword_item.this[each.key].private_key != ""
      error_message = "The 1Password item must contain a private key in its top-level private_key field."
    }
  }
}
