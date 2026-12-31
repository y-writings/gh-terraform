module "github_actions_environments" {
  source = "../modules/github_actions_environments"

  for_each = {
    for key, repository in local.repositories : key => repository
    if length(try(repository.actions_environments, {})) > 0
  }

  repository_name = module.repository[each.key].name
  environments    = each.value.actions_environments
}
