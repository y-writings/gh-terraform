locals {
  github_app_token_presets = {
    pr_creator = {
      vault_name              = "dev"
      item_title              = "pr-creator-bot"
      app_id_section          = "info"
      app_id_field            = "app_id"
      private_key_secret_name = "PR_CREATOR_APP_PRIVATE_KEY"
      app_id_variable_name    = "PR_CREATOR_APP_ID"
    }

    pr_approver = {
      vault_name              = "dev"
      item_title              = "pr-approver-bot"
      app_id_section          = "INFO"
      app_id_field            = "app_id"
      private_key_secret_name = "PR_APPROVER_APP_PRIVATE_KEY"
      app_id_variable_name    = "PR_APPROVER_APP_ID"
    }
  }

  pat_token_presets = {
    metrics = {
      vault_name  = "dev"
      item_title  = "metrics-token"
      section     = "info"
      field       = "token"
      secret_name = "METRICS_TOKEN"
    }
  }

  repositories = {
    repo_93e3a3b5 = {
      name = "dotfiles"
    }
    repo_6a83d2cc = {
      name = "templates"
      github_app_tokens = {
        pr_creator  = local.github_app_token_presets.pr_creator
        pr_approver = local.github_app_token_presets.pr_approver
      }
    }
    repo_247d31ce = {
      name = "container"
    }
    repo_7e3c6bbd = {
      name = "karabiner-config"
    }
    repo_5e6c65a5 = {
      name = "gh-terraform"
      github_app_tokens = {
        pr_creator  = local.github_app_token_presets.pr_creator
        pr_approver = local.github_app_token_presets.pr_approver
      }
    }
    repo_fe83b6f2 = {
      name = "y-writings"
    }
    repo_6e7bb53d = {
      name = "calver-beacon-action"
      codeql = {
        languages = ["go"]
      }
      github_app_tokens = {
        pr_creator  = local.github_app_token_presets.pr_creator
        pr_approver = local.github_app_token_presets.pr_approver
      }
    }
    repo_cf0c042d = {
      name = "oc-logger"
    }
    repo_b004ad62 = {
      name = "opencode-keyflow"
    }
    repo_d1f71e9e = {
      name = "driftline"
      codeql = {
        languages = ["go"]
      }
      github_app_tokens = {
        pr_creator  = local.github_app_token_presets.pr_creator
        pr_approver = local.github_app_token_presets.pr_approver
      }
    }
    repo_5fc995a0 = {
      name = "pr-seal-action"
      codeql = {
        languages = ["go"]
      }
      github_app_tokens = {
        pr_creator  = local.github_app_token_presets.pr_creator
        pr_approver = local.github_app_token_presets.pr_approver
      }
    }
    repo_ea2e4c1b = {
      name = "gh-usecase"
      codeql = {
        languages = ["go"]
      }
      github_app_tokens = {
        pr_creator  = local.github_app_token_presets.pr_creator
        pr_approver = local.github_app_token_presets.pr_approver
      }
    }
    repo_ae11b842 = {
      name = "xapi-usecase"
      codeql = {
        languages = ["go"]
      }
      github_app_tokens = {
        pr_creator  = local.github_app_token_presets.pr_creator
        pr_approver = local.github_app_token_presets.pr_approver
      }
    }

    repo_94c3172f = {
      name = "gh-usecase-test"
    }

    repo_509e6c86 = {
      name = "entire-analysis"
      codeql = {
        languages = ["go"]
      }
      github_app_tokens = {
        pr_creator  = local.github_app_token_presets.pr_creator
        pr_approver = local.github_app_token_presets.pr_approver
      }
    }

    repo_b9b990eb = {
      name = "cloudflare-terraform"
    }

    repo_53c354b3 = {
      name = "textus"
    }

    repo_93cc756f = {
      name = "obsidian-scoped-hotkey"
      github_app_tokens = {
        pr_creator  = local.github_app_token_presets.pr_creator
        pr_approver = local.github_app_token_presets.pr_approver
      }
    }

    repo_2e3c7ae0 = {
      name = "skills-reconcile"
      github_app_tokens = {
        pr_creator  = local.github_app_token_presets.pr_creator
        pr_approver = local.github_app_token_presets.pr_approver
      }
    }

    repo_44de0a99 = {
      name = "pr-diff-lens-action"
      github_app_tokens = {
        pr_creator  = local.github_app_token_presets.pr_creator
        pr_approver = local.github_app_token_presets.pr_approver
      }
    }

    repo_afae730b = {
      name = "window-nest"
      github_app_tokens = {
        pr_creator  = local.github_app_token_presets.pr_creator
        pr_approver = local.github_app_token_presets.pr_approver
      }
    }

    repo_ef59bd7a = {
      name = "agent-metrics"
    }

    repo_399c1635 = {
      name = "mlx-d1"
      github_app_tokens = {
        pr_creator  = local.github_app_token_presets.pr_creator
        pr_approver = local.github_app_token_presets.pr_approver
      }
    }

    repo_b8f32a8a = {
      name = "agent-sandbox-templates"
    }

    repo_24dd3869 = {
      name = "telemetry"
    }

    repo_dbc07410 = {
      name = "model-quarantine"
    }
  }
}
