/*
 * SPDX-FileCopyrightText: The terraform-provider-migadu Authors
 * SPDX-License-Identifier: 0BSD
 */

package provider_test

import (
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func assertBody(t *testing.T, got recordedBody, want map[string]any) {
	t.Helper()
	for key, value := range want {
		if !reflect.DeepEqual(got.body[key], value) {
			t.Errorf("%s %s = %#v, want %#v", got.method, key, got.body[key], value)
		}
	}
}

func TestMailboxResource_UnsetAttributesKeepStateOnUpdate(t *testing.T) {
	server, requests := recordingAPI(t)
	config := func(extra, name string) string {
		return providerConfig(server.URL) + `
			resource "migadu_mailbox" "test" {
				local_part  = "test"
				domain_name = "example.com"
				password    = "secret"
				name        = "` + name + `"
				` + extra + `
			}
		`
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config(`
				password_recovery_email = "recovery@example.com"
				spam_action             = "folder"
				spam_aggressiveness     = "strict"
				auto_respond_subject    = "away"
				auto_respond_body       = "back soon"
				footer_plain_body       = "plain"
				footer_html_body        = "<p>html</p>"
				sender_denylist         = ["deny@example.com"]
				sender_allowlist        = ["allow@example.com"]
				recipient_denylist      = ["recipient@example.com"]
				delegations             = ["delegate@example.com"]
			`, "Some Name")},
			{
				Config: config(`password_recovery_email = "recovery@example.com"`, "Other Name"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("migadu_mailbox.test", "spam_action", "folder"),
					resource.TestCheckResourceAttr("migadu_mailbox.test", "footer_plain_body", "plain"),
					resource.TestCheckTypeSetElemAttr("migadu_mailbox.test", "delegations.*", "delegate@example.com"),
				),
			},
		},
	})

	got := requests()
	assertBody(t, got[len(got)-1], map[string]any{
		"name":                "Other Name",
		"spam_action":         "folder",
		"spam_aggressiveness": "strict",
		"autorespond_subject": "away",
		"autorespond_body":    "back soon",
		"footer_plain_body":   "plain",
		"footer_html_body":    "<p>html</p>",
		"sender_denylist":     []any{"deny@example.com"},
		"sender_allowlist":    []any{"allow@example.com"},
		"recipient_denylist":  []any{"recipient@example.com"},
		"delegations":         []any{"delegate@example.com"},
	})
}

func TestIdentityResource_UnsetFootersKeepStateOnUpdate(t *testing.T) {
	server, requests := recordingAPI(t)
	config := func(extra, name string) string {
		return providerConfig(server.URL) + `
			resource "migadu_identity" "test" {
				domain_name  = "example.com"
				local_part   = "test"
				identity     = "alias"
				password     = "secret"
				password_use = "custom"
				name         = "` + name + `"
				` + extra + `
			}
		`
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config("footer_active = true\nfooter_plain_body = \"plain\"\nfooter_html_body = \"<p>html</p>\"", "Some Name")},
			{
				Config: config("", "Other Name"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("migadu_identity.test", "footer_plain_body", "plain"),
					resource.TestCheckResourceAttr("migadu_identity.test", "footer_html_body", "<p>html</p>"),
				),
			},
		},
	})

	got := requests()
	assertBody(t, got[len(got)-1], map[string]any{
		"name":              "Other Name",
		"footer_active":     true,
		"footer_plain_body": "plain",
		"footer_html_body":  "<p>html</p>",
	})
}

func TestAliasResource_UnsetAttributesKeepStateOnUpdate(t *testing.T) {
	server, requests := recordingAPI(t)
	config := func(extra, destination string) string {
		return providerConfig(server.URL) + `
			resource "migadu_alias" "test" {
				local_part   = "test"
				domain_name  = "example.com"
				destinations = ["` + destination + `"]
				` + extra + `
			}
		`
	}

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config("is_internal = true\nexpirable = true\nexpires_on = \"2099-01-01\"\nremove_upon_expiry = true", "a@example.com")},
			{
				Config: config("", "b@example.com"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("migadu_alias.test", "is_internal", "true"),
					resource.TestCheckResourceAttr("migadu_alias.test", "expirable", "true"),
					resource.TestCheckResourceAttr("migadu_alias.test", "remove_upon_expiry", "true"),
				),
			},
		},
	})

	got := requests()
	assertBody(t, got[len(got)-1], map[string]any{
		"is_internal":        true,
		"expireable":         true,
		"expires_on":         "2099-01-01",
		"remove_upon_expiry": true,
	})
}
