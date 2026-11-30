/**
 * Copyright 2026 Google LLC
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

variable "org_id" {
  description = "GCP Organization ID."
  type        = string
}

variable "billing_account" {
  description = "The ID of the billing account to associate projects with."
  type        = string
}

variable "folder_id" {
  description = "The folder ID where the CI/CD project should be created."
  type        = string
}

variable "project_prefix" {
  description = "Prefix to use for project names."
  type        = string
}

variable "default_region" {
  description = "Default region to create resources where applicable."
  type        = string
}

variable "app_infra_repos" {
  description = "A list of repositories / workloads to create pipelines for."
  type        = list(string)
}

variable "remote_tfstate_bucket" {
  description = "Bucket with remote state data to be used by the pipeline."
  type        = string
}

variable "enforce_vpcsc" {
  description = "Whether to enforce VPC Service Controls."
  type        = bool
  default     = false
}

variable "access_context_manager_policy_id" {
  description = "Access Context Manager Policy ID."
  type        = string
  default     = ""
}

variable "perimeter_name" {
  description = "VPC Service Controls Perimeter Name."
  type        = string
  default     = ""
}

variable "project_budget" {
  description = "Budget configuration."
  type        = any
  default     = {}
}

variable "project_deletion_policy" {
  description = "The deletion policy for the project created."
  type        = string
  default     = "PREVENT"
}

variable "bucket_prefix" {
  description = "Name prefix to use for state bucket created."
  type        = string
  default     = "bkt"
}

variable "gl_repos" {
  description = "Configuration for GitLab Repositories (owner)."
  type = object({
    owner = string
  })

  validation {
    condition     = var.gl_repos != null && can(regex("^[a-zA-Z0-9][-a-zA-Z0-9_.]*(/[a-zA-Z0-9][-a-zA-Z0-9_.]*)*$", var.gl_repos.owner))
    error_message = "The gl_repos variable and gl_repos.owner must not be null/empty and must contain only alphanumeric characters, dashes, underscores, periods, or forward slashes for subgroups."
  }
}

variable "cicd_runner_repo" {
  description = "GitLab repository name for the CI/CD runner image."
  type        = string
  default     = "gcp-cicd-runner"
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

variable "universe_prefix" {
  description = "The universe short name prefix to prepend to the project ID (e.g., 'eu0'). A colon (:) is automatically appended to the project ID, and a hyphen (-) is used for the state bucket name."
  type        = string
  default     = ""

  validation {
    condition     = var.universe_prefix == "" || can(regex("^[a-z0-9]+$", var.universe_prefix))
    error_message = "The universe_prefix variable must be empty or contain only lowercase alphanumeric characters."
  }
}

variable "enable_confidential_space" {
  description = "Whether to enable Confidential Space resources."
  type        = bool
  default     = true
  nullable    = false
}

variable "billing_budget_available" {
  description = "Indicate that billing budget API is available."
  type        = bool
  default     = true
  nullable    = false
}

variable "activate_apis" {
  description = "Additional APIs to enable in the App Infra project"
  type        = list(string)
  default     = []
}
