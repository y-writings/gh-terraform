variable "repository_name" {
  description = "Repository name"
  type        = string

  validation {
    condition     = trimspace(var.repository_name) != ""
    error_message = "repository_name must be a non-empty string."
  }
}

variable "environments" {
  description = "GitHub Actions environments and their optional 1Password-backed credentials."
  type = map(object({
    name                    = string
    branch                  = string
    reviewer_user_ids       = list(number)
    prevent_self_review     = bool
    can_admins_bypass       = bool
    vault_name              = optional(string)
    item_title              = optional(string)
    private_key_secret_name = optional(string)
    variable_section        = optional(string)
    variables               = optional(map(string), {})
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
      (length(env.variables) == 0
        ? (
          env.vault_name == null &&
          env.item_title == null &&
          env.private_key_secret_name == null &&
          env.variable_section == null
        )
        : try(
          trimspace(env.vault_name) != "" &&
          trimspace(env.item_title) != "" &&
          trimspace(env.private_key_secret_name) != "" &&
          trimspace(env.variable_section) != "" &&
          alltrue([
            for variable_name, field_name in env.variables :
            trimspace(variable_name) != "" && trimspace(field_name) != ""
          ]),
          false
        )
      )
    ])
    error_message = "Each environment must have a name, a branch, and 1 to 6 positive reviewer user IDs. Provide either no credentials or complete 1Password lookup fields, a private key secret name, and at least one variable mapping."
  }
}
