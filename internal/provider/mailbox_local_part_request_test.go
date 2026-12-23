/*
 * SPDX-FileCopyrightText: The terraform-provider-migadu Authors
 * SPDX-License-Identifier: 0BSD
 */

package provider_test

import (
	"bytes"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/hashicorp/terraform-plugin-testing/plancheck"
	"github.com/metio/migadu-client.go/simulator"
)

// capturedResponse holds an answer of the simulator so that it can be
// rewritten before it reaches the provider.
type capturedResponse struct {
	header http.Header
	status int
	body   bytes.Buffer
}

func (c *capturedResponse) Header() http.Header         { return c.header }
func (c *capturedResponse) Write(b []byte) (int, error) { return c.body.Write(b) }
func (c *capturedResponse) WriteHeader(status int)      { c.status = status }

// lowerCasingAPI forwards to the simulator and lower-cases the top-level
// local_part of a successful GET answer, the way Migadu would if it normalised
// the spelling of a local part. Answers without that field, such as the list of
// mailboxes, pass unchanged.
func lowerCasingAPI(t *testing.T) *httptest.Server {
	t.Helper()
	api := simulator.MigaduAPI(t, &simulator.State{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			api(w, r)
			return
		}
		captured := &capturedResponse{header: http.Header{}, status: http.StatusOK}
		api(captured, r)
		body := captured.body.Bytes()
		if captured.status == http.StatusOK {
			object := map[string]any{}
			if err := json.Unmarshal(body, &object); err == nil {
				if localPart, ok := object["local_part"].(string); ok {
					object["local_part"] = strings.ToLower(localPart)
					if rewritten, err := json.Marshal(object); err == nil {
						body = rewritten
					}
				}
			}
		}
		maps.Copy(w.Header(), captured.header)
		w.Header().Del("Content-Length")
		w.WriteHeader(captured.status)
		_, _ = w.Write(body)
	}))
	t.Cleanup(server.Close)
	return server
}

func TestMailboxResource_LocalPartSpellingKeptOnRead(t *testing.T) {
	server := lowerCasingAPI(t)
	config := providerConfig(server.URL) + `
		resource "migadu_mailbox" "test" {
			local_part  = "Info"
			domain_name = "example.com"
			password    = "secret"
			name        = "Some Name"
		}
	`

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: config,
				Check: resource.ComposeAggregateTestCheckFunc(
					resource.TestCheckResourceAttr("migadu_mailbox.test", "local_part", "Info"),
					resource.TestCheckResourceAttr("migadu_mailbox.test", "id", "Info@example.com"),
				),
			},
			{
				ResourceName:            "migadu_mailbox.test",
				ImportState:             true,
				ImportStateId:           "Info@example.com",
				ImportStateVerify:       true,
				ImportStateVerifyIgnore: []string{"password"},
			},
			{
				Config: config,
				ConfigPlanChecks: resource.ConfigPlanChecks{
					PreApply: []plancheck.PlanCheck{plancheck.ExpectEmptyPlan()},
				},
			},
		},
	})
}
