terraform {
  backend "gcs" {
    prefix = "work-repositories"
  }
}
