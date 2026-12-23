/*
 * SPDX-FileCopyrightText: The terraform-provider-migadu Authors
 * SPDX-License-Identifier: 0BSD
 */

package provider

import (
	"errors"
	"fmt"
	"net/http"

	"github.com/metio/migadu-client.go/client"
)

func standardAPIErrorDetail(err error) string {
	return "While calling the API, an unexpected error was returned in the response. " +
		"Please contact the provider developer if you are unsure how to resolve the error.\n\n" +
		"Error: " + err.Error()
}

func standardImportErrorDetail(format string, id string) string {
	return fmt.Sprintf("Expected import identifier with format: '%s' Got: '%s'", format, id)
}

// isNotFound reports whether err carries Migadu's answer that the object does not exist.
func isNotFound(err error) bool {
	requestError, ok := errors.AsType[*client.RequestError](err)
	return ok && requestError.StatusCode == http.StatusNotFound
}
