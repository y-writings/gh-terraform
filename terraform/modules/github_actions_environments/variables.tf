variable "repository_name" {
  description = "Repository name"
  type        = string

  validation {
    condition     = trimspace(var.repository_name) != ""
    error_message = "repository_name must be a non-empty string."
  }
}

variable "environments" {
  description = "GitHub Actions environments and their 1Password-backed credentials."
  type = map(object({
    name                    = string
    branch                  = string
    reviewer_user_ids       = list(number)
    prevent_self_review     = bool
    can_admins_bypass       = bool
    vault_name              = string
    item_title              = string
    private_key_secret_name = string
    variable_section        = string
    variables               = map(string)
  }))
  default = {}

  validation {
    condition = alltrue([
      for env in values(var.environments) :
      trimspace(env.name) != "" &&
      trimspace(env.branch) != "" &&
      length(env.reviewer_user_ids) > 0 &&
      length(env.reviewer_user_ids) <= 6 &&
      alltrue([for user_id in env.reviewer_user_ids : user_id > 0]) &&
      trimspace(env.vault_name) != "" &&
      trimspace(env.item_title) != "" &&
      trimspace(env.private_key_secret_name) != "" &&
      trimspace(env.variable_section) != "" &&
      length(env.variables) > 0 &&
      alltrue([
        for variable_name, field_name in env.variables :
        trimspace(variable_name) != "" && trimspace(field_name) != ""
      ])
    ])
    error_message = "Each environment must have a name, branch, 1 to 6 positive reviewer user IDs, 1Password lookup fields, a private key secret name, and at least one variable mapping."
  }
}
