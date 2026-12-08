/*
 * SPDX-FileCopyrightText: The terraform-provider-migadu Authors
 * SPDX-License-Identifier: 0BSD
 */

package provider_test

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/metio/migadu-client.go/simulator"
)

type recordedBody struct {
	method string
	body   map[string]any
}

// recordingAPI forwards to the simulator and keeps the JSON body of every
// request that writes.
func recordingAPI(t *testing.T) (*httptest.Server, func() []recordedBody) {
	t.Helper()
	api := simulator.MigaduAPI(t, &simulator.State{})
	var mu sync.Mutex
	var recorded []recordedBody
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost || r.Method == http.MethodPut {
			raw, err := io.ReadAll(r.Body)
			if err != nil {
				t.Errorf("reading request body: %v", err)
			}
			r.Body = io.NopCloser(bytes.NewReader(raw))
			body := map[string]any{}
			if err := json.Unmarshal(raw, &body); err != nil {
				t.Errorf("decoding request body: %v", err)
			}
			mu.Lock()
			recorded = append(recorded, recordedBody{method: r.Method, body: body})
			mu.Unlock()
		}
		api(w, r)
	}))
	t.Cleanup(server.Close)
	return server, func() []recordedBody {
		mu.Lock()
		defer mu.Unlock()
		return append([]recordedBody(nil), recorded...)
	}
}

var permissionKeys = []string{"may_send", "may_receive", "may_access_imap", "may_access_pop3", "may_access_managesieve"}

func assertPermissions(t *testing.T, got recordedBody, want map[string]bool) {
	t.Helper()
	for _, key := range permissionKeys {
		if got.body[key] != want[key] {
			t.Errorf("%s %s = %v, want %v", got.method, key, got.body[key], want[key])
		}
	}
}

func TestMailboxResource_UnsetPermissions_Requests(t *testing.T) {
	server, requests := recordingAPI(t)

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: providerConfig(server.URL) + `
					resource "migadu_mailbox" "test" {
						local_part  = "test"
						domain_name = "example.com"
						password    = "secret"
						name        = "Some Name"
					}
				`,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("migadu_mailbox.test", "may_send", "true"),
					resource.TestCheckResourceAttr("migadu_mailbox.test", "may_access_manage_sieve", "false"),
				),
			},
			{
				Config: providerConfig(server.URL) + `
					resource "migadu_mailbox" "test" {
						local_part  = "test"
						domain_name = "example.com"
						password    = "secret"
						name        = "Other Name"
					}
				`,
			},
		},
	})

	got := requests()
	if len(got) < 2 {
		t.Fatalf("recorded %d write requests, want at least 2", len(got))
	}
	defaults := map[string]bool{"may_send": true, "may_receive": true, "may_access_imap": true, "may_access_pop3": true, "may_access_managesieve": false}
	assertPermissions(t, got[0], defaults)
	assertPermissions(t, got[len(got)-1], defaults)
}

func TestMailboxResource_UnsetPermissionsKeepStateOnUpdate(t *testing.T) {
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
			{Config: config("may_send = false\nmay_access_manage_sieve = true", "Some Name")},
			{
				Config: config("", "Other Name"),
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("migadu_mailbox.test", "may_send", "false"),
					resource.TestCheckResourceAttr("migadu_mailbox.test", "may_access_manage_sieve", "true"),
				),
			},
		},
	})

	got := requests()
	want := map[string]bool{"may_send": false, "may_receive": true, "may_access_imap": true, "may_access_pop3": true, "may_access_managesieve": true}
	assertPermissions(t, got[0], want)
	assertPermissions(t, got[len(got)-1], want)
}

func TestIdentityResource_UnsetPermissions_Requests(t *testing.T) {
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
			{Config: config("", "Some Name")},
			{Config: config("", "Other Name")},
		},
	})

	got := requests()
	if len(got) < 2 {
		t.Fatalf("recorded %d write requests, want at least 2", len(got))
	}
	defaults := map[string]bool{"may_send": true, "may_receive": true, "may_access_imap": true, "may_access_pop3": true, "may_access_managesieve": false}
	assertPermissions(t, got[0], defaults)
	assertPermissions(t, got[len(got)-1], defaults)
}

func TestIdentityResource_UnsetPermissionsKeepStateOnUpdate(t *testing.T) {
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
			{Config: config("may_receive = false", "Some Name")},
			{Config: config("", "Other Name")},
		},
	})

	got := requests()
	want := map[string]bool{"may_send": true, "may_receive": false, "may_access_imap": true, "may_access_pop3": true, "may_access_managesieve": false}
	assertPermissions(t, got[0], want)
	assertPermissions(t, got[len(got)-1], want)
}
