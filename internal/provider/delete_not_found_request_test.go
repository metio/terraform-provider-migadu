/*
 * SPDX-FileCopyrightText: The terraform-provider-migadu Authors
 * SPDX-License-Identifier: 0BSD
 */

package provider_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/metio/migadu-client.go/simulator"
)

// deleteNotFoundAPI serves the simulated Migadu API but answers every DELETE
// with 404 while keeping the object, so that the refresh before destroy keeps
// the resource in the state and Terraform reaches Delete, which meets the 404.
func deleteNotFoundAPI(t *testing.T) *httptest.Server {
	t.Helper()
	api := simulator.MigaduAPI(t, &simulator.State{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodDelete {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		api.ServeHTTP(w, r)
	}))
	t.Cleanup(server.Close)
	return server
}

func testDeleteNotFound(t *testing.T, config string) {
	t.Helper()
	server := deleteNotFoundAPI(t)
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: providerConfig(server.URL) + config},
		},
	})
}

func TestMailboxResource_Delete_NotFound(t *testing.T) {
	testDeleteNotFound(t, `
		resource "migadu_mailbox" "test" {
			local_part  = "test"
			domain_name = "example.com"
			password    = "secret"
			name        = "Some Name"
		}
	`)
}

func TestAliasResource_Delete_NotFound(t *testing.T) {
	testDeleteNotFound(t, `
		resource "migadu_alias" "test" {
			local_part   = "test"
			domain_name  = "example.com"
			destinations = ["other@example.com"]
		}
	`)
}

func TestIdentityResource_Delete_NotFound(t *testing.T) {
	testDeleteNotFound(t, `
		resource "migadu_identity" "test" {
			domain_name  = "example.com"
			local_part   = "test"
			identity     = "x"
			password_use = "none"
			name         = "Some Name"
		}
	`)
}

func TestRewriteRuleResource_Delete_NotFound(t *testing.T) {
	testDeleteNotFound(t, `
		resource "migadu_rewrite_rule" "test" {
			domain_name     = "example.com"
			name            = "test"
			local_part_rule = "test-*"
			order_num       = 1
			destinations    = ["other@example.com"]
		}
	`)
}
