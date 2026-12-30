module "github_actions_environments" {
  source = "../modules/github_actions_environments"

  for_each = {
    for key, repository in local.repositories : key => repository
    if length(try(repository.actions_environments, {})) > 0
  }

  depends_on = [module.repository]

  repository_name = each.value.name
  environments    = each.value.actions_environments
}
