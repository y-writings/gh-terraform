mock_provider "github" {}

run "public_repositories" {
  command = plan
}
