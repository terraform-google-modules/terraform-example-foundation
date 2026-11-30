/**
 * Copyright 2021 Google LLC
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 *      http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 */

variable "default_region" {
  description = "Default region to create resources where applicable."
  type        = string
  default     = "us-central1"
}

variable "project_budget" {
  description = <<EOT
  Budget configuration.
  budget_amount: The amount to use as the budget.
  alert_spent_percents: A list of percentages of the budget to alert on when threshold is exceeded.
  alert_pubsub_topic: The name of the Cloud Pub/Sub topic where budget related messages will be published, in the form of `projects/{project_id}/topics/{topic_id}`.
  alert_spend_basis: The type of basis used to determine if spend has passed the threshold. Possible choices are `CURRENT_SPEND` or `FORECASTED_SPEND` (default).
  EOT
  type = object({
    budget_amount        = optional(number, 1000)
    alert_spent_percents = optional(list(number), [1.2])
    alert_pubsub_topic   = optional(string, null)
    alert_spend_basis    = optional(string, "FORECASTED_SPEND")
  })
  default = {}
}

variable "remote_state_bucket" {
  description = "Backend bucket to load Terraform Remote State Data from previous steps."
  type        = string
}

variable "universe_domain" {
  description = "The universe domain to use for Google Cloud APIs. This defines the API endpoint boundary for your deployment. The default is 'googleapis.com' for the standard public Google Cloud. Modify this value if you are deploying to isolated environments like Google Cloud Dedicated (GCD)."
  type        = string
  default     = "googleapis.com"
}

variable "tfc_org_name" {
  description = "Name of the TFC organization"
  type        = string
  default     = ""
}

variable "project_deletion_policy" {
  description = "The deletion policy for the project created."
  type        = string
  default     = "PREVENT"
}

variable "iam_propagation_sleep_duration" {
  description = "The duration to wait for IAM propagation across Cloud Build, Storage, and Artifact Registry (e.g., 60s, 2m)."
  type        = string
  default     = "60s"
}

variable "bucket_prefix" {
  description = "Name prefix to use for state bucket created."
  type        = string
  default     = "bkt"
}

variable "terraform_docker_tag_version" {
  description = "TAG version of the terraform docker image."
  type        = string
  default     = "v1"
}

variable "gh_repos" {
  description = "Configuration for GitHub Repositories (owner)."
  type = object({
    owner = string
  })
  default = null
}

variable "gh_token" {
  description = "Personal access token for GitHub."
  type        = string
  default     = ""
  sensitive   = true
}

variable "gl_repos" {
  description = "Configuration for GitLab Repositories (owner)."
  type = object({
    owner = string
  })
  default = null
}

variable "gitlab_token" {
  description = "Personal access token for GitLab."
  type        = string
  default     = ""
  sensitive   = true
}

variable "gitlab_url" {
  description = "GitLab URL."
  type        = string
  default     = "https://gitlab.com"
}

variable "allowed_audiences" {
  description = "Workload Identity Pool Provider allowed audiences."
  type        = list(string)
  default     = []
}

variable "enable_confidential_space" {
  description = "Enable Confidential Space project, service account, and workload IAM."
  type        = bool
  default     = true
  nullable    = false
}

variable "activate_apis" {
  description = "Additional APIs to enable in the App Infra project"
  type        = list(string)
  default     = []
}
