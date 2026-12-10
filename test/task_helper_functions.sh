#!/usr/bin/env bash
# Copyright 2026 Google LLC
#
# Licensed under the Apache License, Version 2.0 (the "License");
# you may not use this file except in compliance with the License.
# You may obtain a copy of the License at
#
#      http://www.apache.org/licenses/LICENSE-2.0
#
# Unless required by applicable law or agreed to in writing, software
# distributed under the License is distributed on an "AS IS" BASIS,
# WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
# See the License for the specific language governing permissions and
# limitations under the License.

# This hook prepares required .tfvars files for broken symlinks in env directories
# during test_lint.sh validation and cleans up created files on exit.

if [[ "$(basename "${0:-}")" == "test_lint.sh" ]]; then
  REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
  CREATED_TFVARS=()

  prepare_broken_symlink_tfvars() {
    while IFS= read -r symlink; do
      target_path="$(readlink -m "$symlink")"
      if [[ ! -e "$target_path" ]]; then
        target_dir="$(dirname "$target_path")"
        base_name="$(basename "$target_path")"
        example_file=""
        if [[ "$base_name" =~ \.auto\.tfvars$ ]]; then
          example_name="${base_name%.auto.tfvars}.auto.example.tfvars"
          [[ -f "$target_dir/$example_name" ]] && example_file="$target_dir/$example_name"
        elif [[ "$base_name" =~ \.tfvars$ ]]; then
          example_name="${base_name%.tfvars}.example.tfvars"
          [[ -f "$target_dir/$example_name" ]] && example_file="$target_dir/$example_name"
        fi

        if [[ -n "$example_file" && -f "$example_file" && ! -e "$target_path" ]]; then
          cp "$example_file" "$target_path"
          CREATED_TFVARS+=("$target_path")
        fi
      fi
    done < <(find "$REPO_ROOT" -name "*.tfvars" -type l)
  }

  cleanup_created_tfvars() {
    if [[ "${#CREATED_TFVARS[@]}" -gt 0 ]]; then
      for file in "${CREATED_TFVARS[@]}"; do
        if [[ -f "$file" ]]; then
          rm -f "$file"
        fi
      done
      CREATED_TFVARS=()
    fi
  }

  prepare_broken_symlink_tfvars

  # Chain cleanup into the developer-tools finish() handler if present
  if declare -f finish >/dev/null; then
    eval "original_finish() { $(declare -f finish | tail -n +3)"
    finish() {
      cleanup_created_tfvars
      original_finish
    }
  else
    trap cleanup_created_tfvars EXIT INT TERM
  fi
fi
