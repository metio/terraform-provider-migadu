# SPDX-FileCopyrightText: The terraform-provider-migadu Authors
# SPDX-License-Identifier: 0BSD

resource "migadu_domain" "example" {
  name                = "example.com"
  greylisting_enabled = false
}
