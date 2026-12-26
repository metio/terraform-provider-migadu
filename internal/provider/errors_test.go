/*
 * SPDX-FileCopyrightText: The terraform-provider-migadu Authors
 * SPDX-License-Identifier: 0BSD
 */

package provider

import (
	"errors"
	"fmt"
	"testing"

	"github.com/metio/migadu-client.go/client"
)

func TestIsNotFound(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{name: "nil", err: nil, want: false},
		{name: "plain", err: errors.New("x"), want: false},
		{name: "wrapped-404", err: fmt.Errorf("DeleteAlias: %w", &client.RequestError{StatusCode: 404}), want: true},
		{name: "wrapped-409", err: fmt.Errorf("DeleteAlias: %w", &client.RequestError{StatusCode: 409}), want: false},
		{name: "wrapped-500", err: fmt.Errorf("DeleteAlias: %w", &client.RequestError{StatusCode: 500}), want: false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isNotFound(tt.err); got != tt.want {
				t.Errorf("isNotFound(%v) = %v, want %v", tt.err, got, tt.want)
			}
		})
	}
}
