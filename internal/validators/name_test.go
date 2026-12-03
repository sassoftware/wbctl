// Copyright © 2026, SAS Institute Inc., Cary, NC, USA.  All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0

package validators_test

import (
	"testing"

	"github.com/sassoftware/wbctl/internal/validators"
	"github.com/stretchr/testify/require"
)

func TestValidateName(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:    "letters",
			input:   "name",
			wantErr: false,
		},
		{
			name:    "digits",
			input:   "123",
			wantErr: false,
		},
		{
			name:    "underscore and hyphen",
			input:   "my_job-1",
			wantErr: false,
		},
		{
			name:    "empty",
			input:   "",
			wantErr: true,
		},
		{
			name:    "space",
			input:   "bad name",
			wantErr: true,
		},
		{
			name:    "dot",
			input:   "bad.name",
			wantErr: true,
		},
		{
			name:    "slash",
			input:   "bad/name",
			wantErr: true,
		},
		{
			name:    "trailing newline",
			input:   "bad\n",
			wantErr: true,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := validators.ValidateName(tt.input)
			if tt.wantErr {
				require.Error(t, err)
				return
			}

			require.NoError(t, err)
		})
	}
}
