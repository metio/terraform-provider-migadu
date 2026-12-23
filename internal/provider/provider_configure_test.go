/*
 * SPDX-FileCopyrightText: The terraform-provider-migadu Authors
 * SPDX-License-Identifier: 0BSD
 */

package provider_test

import (
	"fmt"
	"net/http/httptest"
	"regexp"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
	"github.com/metio/migadu-client.go/simulator"
)

func timeoutConfig(endpoint, timeoutLine string) string {
	return fmt.Sprintf(`
		provider "migadu" {
			username = "username"
			token    = "token"
			endpoint = "%s"
			%s
		}

		data "migadu_mailboxes" "test" {
			domain_name = "example.com"
		}
	`, endpoint, timeoutLine)
}

func TestMigaduProvider_Configure_Invalid_Timeout(t *testing.T) {
	testCases := map[string]struct {
		attribute string
		env       string
	}{
		"attribute-zero":     {attribute: "timeout = 0"},
		"attribute-negative": {attribute: "timeout = -1"},
		"env-zero":           {env: "0"},
		"env-negative":       {env: "-5"},
	}

	for name, testCase := range testCases {
		t.Run(name, func(t *testing.T) {
			if testCase.env != "" {
				t.Setenv("MIGADU_TIMEOUT", testCase.env)
			}
			server := httptest.NewServer(simulator.MigaduAPI(t, &simulator.State{}))
			defer server.Close()

			resource.UnitTest(t, resource.TestCase{
				ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
				Steps: []resource.TestStep{
					{
						Config:      timeoutConfig(server.URL, testCase.attribute),
						ExpectError: regexp.MustCompile("Invalid Migadu API Timeout"),
					},
				},
			})
		})
	}
}

func TestMigaduProvider_Configure_Positive_Timeout(t *testing.T) {
	t.Parallel()
	server := httptest.NewServer(simulator.MigaduAPI(t, &simulator.State{}))
	defer server.Close()

	resource.UnitTest(t, resource.TestCase{
		ProtoV6ProviderFactories: testAccProtoV6ProviderFactories,
		Steps: []resource.TestStep{
			{
				Config: timeoutConfig(server.URL, "timeout = 1"),
			},
		},
	})
}
