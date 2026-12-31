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

    codex_review = {
      vault_name  = "dev"
      item_title  = "codex-review-token"
      section     = "info"
      field       = "token"
      secret_name = "CODEX_REVIEW_PAT"
    }
  }

  actions_environment_presets = {
    deployment_protection_probe = {
      name                = "deployment-protection-probe"
      branch              = "main"
      reviewer_user_ids   = [96107941]
      prevent_self_review = false
      can_admins_bypass   = false
    }
    templates_sync_pilot = {
      name                    = "templates-sync-pilot"
      branch                  = "main"
      reviewer_user_ids       = [96107941]
      prevent_self_review     = false
      can_admins_bypass       = false
      vault_name              = "dev"
      item_title              = "templates-sync-bot"
      private_key_secret_name = "TEMPLATES_SYNC_APP_PRIVATE_KEY"
      variable_section        = "info"
      variables = {
        TEMPLATES_SYNC_APP_ID               = "app_id"
        TEMPLATES_SYNC_INSTALLATION_ID      = "installation_id"
        TEMPLATES_SYNC_BOT_ID               = "bot_id"
        TEMPLATES_SYNC_TARGET_REPOSITORY_ID = "target_repository_id"
      }
    }
  }

  repositories = {
    repo_93e3a3b5 = {
      name = "dotfiles"
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
    }
    repo_6a83d2cc = {
      name = "templates"
      actions_environments = {
        deployment_protection_probe = local.actions_environment_presets.deployment_protection_probe
        templates_sync_pilot        = local.actions_environment_presets.templates_sync_pilot
      }
      github_app_tokens = {
        pr_creator  = local.github_app_token_presets.pr_creator
        pr_approver = local.github_app_token_presets.pr_approver
      }
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
    }
    repo_247d31ce = {
      name = "container"
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
    }
    repo_7e3c6bbd = {
      name = "karabiner-config"
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
    }
    repo_5e6c65a5 = {
      name = "gh-terraform"
      github_app_tokens = {
        pr_creator  = local.github_app_token_presets.pr_creator
        pr_approver = local.github_app_token_presets.pr_approver
      }
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
    }
    repo_fe83b6f2 = {
      name = "y-writings"
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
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
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
    }
    repo_cf0c042d = {
      name = "oc-logger"
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
    }
    repo_b004ad62 = {
      name = "opencode-keyflow"
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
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
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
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
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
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
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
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
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
    }

    repo_94c3172f = {
      name = "gh-usecase-test"
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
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
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
    }

    repo_b9b990eb = {
      name = "cloudflare-terraform"
      github_app_tokens = {
        pr_approver = local.github_app_token_presets.pr_approver
      }
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
    }

    repo_53c354b3 = {
      name = "textus"
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
    }

    repo_93cc756f = {
      name = "obsidian-scoped-hotkey"
      github_app_tokens = {
        pr_creator  = local.github_app_token_presets.pr_creator
        pr_approver = local.github_app_token_presets.pr_approver
      }
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
    }

    repo_2e3c7ae0 = {
      name = "skills-reconcile"
      github_app_tokens = {
        pr_creator  = local.github_app_token_presets.pr_creator
        pr_approver = local.github_app_token_presets.pr_approver
      }
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
    }

    repo_44de0a99 = {
      name = "pr-diff-lens-action"
      github_app_tokens = {
        pr_creator  = local.github_app_token_presets.pr_creator
        pr_approver = local.github_app_token_presets.pr_approver
      }
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
    }

    repo_afae730b = {
      name = "window-nest"
      github_app_tokens = {
        pr_creator  = local.github_app_token_presets.pr_creator
        pr_approver = local.github_app_token_presets.pr_approver
      }
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
    }

    repo_ef59bd7a = {
      name = "agent-metrics"
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
    }

    repo_399c1635 = {
      name = "mlx-d1"
      github_app_tokens = {
        pr_creator  = local.github_app_token_presets.pr_creator
        pr_approver = local.github_app_token_presets.pr_approver
      }
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
    }

    repo_b8f32a8a = {
      name = "agent-sandbox-templates"
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
    }

    repo_24dd3869 = {
      name = "telemetry"
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
    }

    repo_dbc07410 = {
      name = "model-quarantine"
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
    }

    repo_dd4b4d89 = {
      name = "lafnel"
      github_app_tokens = {
        pr_creator  = local.github_app_token_presets.pr_creator
        pr_approver = local.github_app_token_presets.pr_approver
      }
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
    }

    repo_9fc36115 = {
      name = "pr-title-action"
      github_app_tokens = {
        pr_creator  = local.github_app_token_presets.pr_creator
        pr_approver = local.github_app_token_presets.pr_approver
      }
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
    }
    repo_ea849b66 = {
      name = "google-cloud-terraform"
      github_app_tokens = {
        pr_creator  = local.github_app_token_presets.pr_creator
        pr_approver = local.github_app_token_presets.pr_approver
      }
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
    }

    repo_0f26a185 = {
      name = "agent-eval"
      github_app_tokens = {
        pr_creator  = local.github_app_token_presets.pr_creator
        pr_approver = local.github_app_token_presets.pr_approver
      }
      pat_tokens = {
        codex_review = local.pat_token_presets.codex_review
      }
    }
  }
}
