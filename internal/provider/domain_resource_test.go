/*
 * SPDX-FileCopyrightText: The terraform-provider-migadu Authors
 * SPDX-License-Identifier: 0BSD
 */

package provider_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"regexp"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestDomainResourceLifecycle(t *testing.T) {
	var mu sync.Mutex
	domain := map[string]any{}
	removed := false
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if removed {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		switch r.Method {
		case http.MethodPost:
			if r.URL.Path != "/domains" {
				t.Errorf("unexpected create path %s", r.URL.Path)
			}
			if err := json.NewDecoder(r.Body).Decode(&domain); err != nil {
				t.Error(err)
			}
			if domain["greylisting_enabled"] != false {
				t.Errorf("create omitted false: %v", domain)
			}
			for _, name := range []string{"hosted_dns", "spam_aggressiveness", "mailbox_default_storage_limit"} {
				if _, exists := domain[name]; exists {
					t.Errorf("unconfigured attribute %s sent in create: %v", name, domain)
				}
			}
			domain["spam_aggressiveness"] = "default"
			domain["mailbox_default_sending_enabled"] = true
			domain["mailbox_default_incoming_limit"] = 500
			delete(domain, "create_default_addresses")
		case http.MethodPatch:
			var update map[string]any
			if err := json.NewDecoder(r.Body).Decode(&update); err != nil {
				t.Error(err)
			}
			if _, ok := update["name"]; ok {
				t.Error("update contained create-only name")
			}
			if _, ok := update["create_default_addresses"]; ok {
				t.Error("update contained create-only option")
			}
			for key, value := range update {
				domain[key] = value
			}
		case http.MethodGet:
			if r.URL.Path != "/domains/example.com" {
				t.Errorf("unexpected read path %s", r.URL.Path)
			}
		default:
			t.Errorf("unexpected method %s", r.Method)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}
		_ = json.NewEncoder(w).Encode(domain)
	}))
	defer server.Close()
	config := func(description string) string {
		return providerConfig(server.URL) + fmt.Sprintf(`
resource "migadu_domain" "test" {
  name = "example.com"
  description = %q
  greylisting_enabled = false
  tags = []
  create_default_addresses = false
}`, description)
	}
	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{Config: config("first"), Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("migadu_domain.test", "greylisting_enabled", "false"),
				resource.TestCheckResourceAttr("migadu_domain.test", "description", "first"),
				resource.TestCheckResourceAttr("migadu_domain.test", "spam_aggressiveness", "default"),
				resource.TestCheckResourceAttr("migadu_domain.test", "mailbox_default_sending_enabled", "true"),
				resource.TestCheckResourceAttr("migadu_domain.test", "mailbox_default_incoming_limit", "500"),
			)},
			{Config: config("updated"), Check: resource.ComposeTestCheckFunc(
				resource.TestCheckResourceAttr("migadu_domain.test", "description", "updated"),
				resource.TestCheckResourceAttr("migadu_domain.test", "mailbox_default_sending_enabled", "true"),
			)},
			{ResourceName: "migadu_domain.test", ImportState: true, ImportStateId: "example.com", ImportStateVerify: true, ImportStateVerifyIdentifierAttribute: "name", ImportStateVerifyIgnore: []string{"create_default_addresses"}},
			{Config: config("updated"), Destroy: true, ExpectError: regexp.MustCompile("Domain Deletion Not Supported")},
			{Config: config("updated"), Destroy: true, PreConfig: func() {
				mu.Lock()
				defer mu.Unlock()
				removed = true
			}},
		},
	})
}
