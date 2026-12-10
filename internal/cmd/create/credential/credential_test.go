// Copyright © 2026, SAS Institute Inc., Cary, NC, USA.  All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0

package credential_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/sassoftware/wbctl/internal/auth0admin"
	"github.com/sassoftware/wbctl/internal/cmd"
	"github.com/sassoftware/wbctl/internal/cmd/create/credential"
	"github.com/sassoftware/wbctl/internal/cmd/flags"
	"github.com/sassoftware/wbctl/internal/constants"
	"github.com/sassoftware/wbctl/internal/osutil"
	"github.com/sassoftware/wbctl/internal/stubs"
	"github.com/spf13/afero"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

const (
	expectedInvalidEndpointErr = "failed to get device token" +
		"\n Caused by:" +
		"\n\t* parse \"a\\nb\": net/url: invalid control character in URL"
	// nolint: gosec
	expectedClientCredentialResponseBody = `
{
	"id": "credential-1",
    "secret": "secret one"
}
`
	expectedGetClientCredentialGETError = "GET ${URL}/auth0Admin/userM2MClients/@myDefaultM2MClient failed\n" +
		" Caused by:\n" +
		"\t* 500 internal server error"
	expectedGetClientCredentialPUTError = "PUT ${URL}/auth0Admin/userM2MClients/@myDefaultM2MClient failed\n" +
		" Caused by:\n" +
		"\t* 500 internal server error"
	expectedCreateClientCredentialError = "PUT ${URL}/auth0Admin/userM2MClients/@myDefaultM2MClient failed\n" +
		" Caused by:\n" +
		"\t* 500 internal server error"
	// nolint: gosec
	clientCredentialJSON = `
{
	"id": "credential-1",
	"secret": "secret one"
}
`
	expectedGetClientCredentialExistsError = "client credential already exists: @myDefaultM2MClient"
)

type createInput struct {
	endpoint string
	dryRun   bool
}

type createExpected struct {
	displays   []string
	err        string
	getCalls   int
	printCalls int
	putCalls   int
	table      string
	tableCount int
	warns      []string
}

type createClientCredentialsTestCase struct {
	name          string
	input         createInput
	mockEndpoints []stubs.StubHTTPEndpoint
	expected      createExpected
}

func TestCreateClientCredentialsCommand(t *testing.T) {
	tests := []createClientCredentialsTestCase{
		{
			name:  "create success",
			input: createInput{},
			mockEndpoints: getCreateClientCredentialsEndpoints(clientCredentialsEndpointsConfig{
				getConfig: stubs.StubHTTPPartialGetConfig{
					ResponseStatus: http.StatusNotFound,
				},
				putConfig: stubs.StubHTTPPartialPutConfig{
					ExpectedRequestBody: `{}`,
					ResponseBody:        expectedClientCredentialResponseBody,
					ResponseStatus:      http.StatusOK,
				},
			}),
			expected: createExpected{
				displays:   []string{stubs.ExpectedDeviceAuthDisplay},
				tableCount: 1,
				table:      "ID\tSECRET\ncredential-1\tsecret one",
				getCalls:   1,
				putCalls:   1,
				printCalls: 1,
			},
		},
		{
			name:  "create success dry run",
			input: createInput{dryRun: true},
			mockEndpoints: getCreateClientCredentialsEndpoints(clientCredentialsEndpointsConfig{
				getConfig: stubs.StubHTTPPartialGetConfig{
					ResponseStatus: http.StatusNotFound,
				},
				putConfig: stubs.StubHTTPPartialPutConfig{
					ExpectedRequestBody: `{}`,
					ResponseBody:        expectedClientCredentialResponseBody,
					ResponseStatus:      http.StatusOK,
				},
			}),
			expected: createExpected{
				displays: []string{stubs.ExpectedDeviceAuthDisplay, `{}`},
				getCalls: 1,
				putCalls: 0,
			},
		},
		{
			name:  "create error",
			input: createInput{},
			mockEndpoints: getCreateClientCredentialsEndpoints(clientCredentialsEndpointsConfig{
				getConfig: stubs.StubHTTPPartialGetConfig{
					ResponseStatus: http.StatusNotFound,
				},
				putConfig: stubs.StubHTTPPartialPutConfig{
					ExpectedRequestBody: `{}`,
					ResponseBody:        "internal server error",
					ResponseStatus:      http.StatusInternalServerError,
				},
			}),
			expected: createExpected{
				err:      expectedCreateClientCredentialError,
				displays: []string{stubs.ExpectedDeviceAuthDisplay},
				getCalls: 1,
				putCalls: 1,
			},
		},
		{
			name:  "get check failed",
			input: createInput{},
			mockEndpoints: getCreateClientCredentialsEndpoints(clientCredentialsEndpointsConfig{
				getConfig: stubs.StubHTTPPartialGetConfig{
					ResponseBody:   "internal server error",
					ResponseStatus: http.StatusInternalServerError,
				},
				putConfig: stubs.StubHTTPPartialPutConfig{
					ExpectedRequestBody: `{}`,
					ResponseBody:        "",
					ResponseStatus:      http.StatusOK,
				},
			}),
			expected: createExpected{
				err:      expectedGetClientCredentialGETError,
				displays: []string{stubs.ExpectedDeviceAuthDisplay},
				getCalls: 1,
				putCalls: 0,
			},
		},
		{
			name:  "credential exists",
			input: createInput{},
			mockEndpoints: getCreateClientCredentialsEndpoints(clientCredentialsEndpointsConfig{
				getConfig: stubs.StubHTTPPartialGetConfig{
					ResponseBody:   clientCredentialJSON,
					ResponseStatus: http.StatusOK,
				},
				putConfig: stubs.StubHTTPPartialPutConfig{
					ExpectedRequestBody: `{}`,
					ResponseBody:        "",
					ResponseStatus:      http.StatusOK,
				},
			}),
			expected: createExpected{
				err:      expectedGetClientCredentialExistsError,
				displays: []string{stubs.ExpectedDeviceAuthDisplay},
				getCalls: 1,
				putCalls: 0,
			},
		},
		{
			name: "invalid endpoint",
			input: createInput{
				endpoint: "a\nb",
			},
			expected: createExpected{
				err: expectedInvalidEndpointErr,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(osutil.HomeEnvVar(), t.TempDir())

			srv, hitCounts := stubs.NewStubHTTPServer(t, tt.mockEndpoints)
			defer srv.Close()

			fsys := afero.NewMemMapFs()
			stubUI := &stubs.StubUI{}
			if tt.input.endpoint == "" {
				tt.input.endpoint = srv.URL
			}
			v := viper.New()
			mockCmd := credential.CreateCommand(context.Background(), v, fsys, stubUI)
			cmd.AddRootFlags(v, mockCmd)
			mockCmd.SetArgs(getCreateArgs(tt))
			mockCmd.PersistentPreRun = flags.BindToViperPreRun(v)
			err := mockCmd.Execute()
			replacements := map[string]string{
				"${PORT}": stubs.Port(t, srv.URL),
				"${HOST}": stubs.Host(t, srv.URL),
				"${URL}":  srv.URL,
			}
			if tt.expected.err != "" {
				expectedErr, actualErr := stubs.Sanitize(tt.expected.err, err.Error(), replacements)
				require.Equal(t, expectedErr, actualErr)
			} else {
				require.NoError(t, err)
			}

			expectedDisplays, actualDisplays := stubs.SanitizeSlice(
				tt.expected.displays,
				stubUI.Displays,
				replacements,
			)
			require.Equal(t,
				expectedDisplays,
				actualDisplays,
				"unexpected display messages: %v",
				stubUI.Displays,
			)
			require.Equal(t, tt.expected.warns, stubUI.Warns, strings.Join(stubUI.Warns, "\n"))
			require.Len(t, stubUI.Tables, tt.expected.tableCount)
			if tt.expected.tableCount > 0 {
				tbl := stubUI.Tables[0]
				require.Equal(t, tt.expected.table, tbl.String())
				require.Equal(t, tt.expected.printCalls, tbl.PrintCalls)
			}
			require.Equal(
				t,
				tt.expected.getCalls,
				hitCounts.Count("GET"+
					auth0admin.Endpoint(constants.WorkbenchEndpointClientCredentials+"/"+constants.ClientCredentialDelegate)),
				"get calls",
			)
			require.Equal(
				t,
				tt.expected.putCalls,
				hitCounts.Count("PUT"+
					auth0admin.Endpoint(constants.WorkbenchEndpointClientCredentials+"/"+constants.ClientCredentialDelegate)),
				"put calls",
			)
		})
	}
}

type updateInput struct {
	endpoint string
	dryRun   bool
}

type updateExpected struct {
	displays    []string
	err         string
	printCalls  int
	table       string
	tableCount  int
	updateCalls int
	warns       []string
}

type updateClientCredentialTestCase struct {
	name          string
	input         updateInput
	mockEndpoints []stubs.StubHTTPEndpoint
	expected      updateExpected
}

func TestUpdateJobCommand(t *testing.T) {
	tests := []updateClientCredentialTestCase{
		{
			name:  "update success",
			input: updateInput{},
			mockEndpoints: getCreateClientCredentialsEndpoints(clientCredentialsEndpointsConfig{
				putConfig: stubs.StubHTTPPartialPutConfig{
					ExpectedRequestBody: `{}`,
					ResponseStatus:      http.StatusOK,
					ResponseBody:        clientCredentialJSON,
				},
			}),
			expected: updateExpected{
				tableCount:  1,
				printCalls:  1,
				table:       "ID\tSECRET\ncredential-1\tsecret one",
				displays:    []string{stubs.ExpectedDeviceAuthDisplay},
				updateCalls: 1,
			},
		},
		{
			name:  "update success dry run",
			input: updateInput{dryRun: true},
			mockEndpoints: getCreateClientCredentialsEndpoints(clientCredentialsEndpointsConfig{
				putConfig: stubs.StubHTTPPartialPutConfig{
					ExpectedRequestBody: `{}`,
					ResponseStatus:      http.StatusOK,
					ResponseBody:        clientCredentialJSON,
				},
			}),
			expected: updateExpected{
				displays:    []string{stubs.ExpectedDeviceAuthDisplay, "{}"},
				updateCalls: 0,
			},
		},
		{
			name:  "update error",
			input: updateInput{},
			mockEndpoints: getCreateClientCredentialsEndpoints(clientCredentialsEndpointsConfig{
				putConfig: stubs.StubHTTPPartialPutConfig{
					ExpectedRequestBody: `{}`,
					ResponseStatus:      http.StatusInternalServerError,
					ResponseBody:        "internal server error",
				},
			}),
			expected: updateExpected{
				err:         expectedGetClientCredentialPUTError,
				displays:    []string{stubs.ExpectedDeviceAuthDisplay},
				updateCalls: 1,
			},
		},
		{
			name: "invalid endpoint",
			input: updateInput{
				endpoint: "a\nb",
			},
			expected: updateExpected{
				err: expectedInvalidEndpointErr,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(osutil.HomeEnvVar(), t.TempDir())
			srv, hitCounts := stubs.NewStubHTTPServer(t, tt.mockEndpoints)
			defer srv.Close()

			fsys := afero.NewMemMapFs()
			stubUI := &stubs.StubUI{}
			if tt.input.endpoint == "" {
				tt.input.endpoint = srv.URL
			}
			v := viper.New()
			mockCmd := credential.UpdateCommand(context.Background(), v, fsys, stubUI)
			cmd.AddRootFlags(v, mockCmd)
			mockCmd.SetArgs(getUpdateArgs(tt))
			mockCmd.PersistentPreRun = flags.BindToViperPreRun(v)
			err := mockCmd.Execute()
			replacements := map[string]string{
				"${PORT}": stubs.Port(t, srv.URL),
				"${HOST}": stubs.Host(t, srv.URL),
				"${URL}":  srv.URL,
			}
			if tt.expected.err != "" {
				expectedErr, actualErr := stubs.Sanitize(tt.expected.err, err.Error(), replacements)
				require.Equal(t, expectedErr, actualErr)
			} else {
				require.NoError(t, err)
			}

			expectedDisplays, actualDisplays := stubs.SanitizeSlice(
				tt.expected.displays,
				stubUI.Displays,
				replacements,
			)
			require.Equal(t,
				expectedDisplays,
				actualDisplays,
				"unexpected display messages: %v",
				stubUI.Displays,
			)
			require.Equal(t, tt.expected.warns, stubUI.Warns, strings.Join(stubUI.Warns, "\n"))
			require.Len(t, stubUI.Tables, tt.expected.tableCount)
			if tt.expected.tableCount > 0 {
				tbl := stubUI.Tables[0]
				require.Equal(t, tt.expected.table, tbl.String())
				require.Equal(t, tt.expected.printCalls, tbl.PrintCalls)
			}
			require.Equal(
				t,
				tt.expected.updateCalls,
				hitCounts.Count("PUT"+
					auth0admin.Endpoint(constants.WorkbenchEndpointClientCredentials+"/"+constants.ClientCredentialDelegate)),
				"update calls",
			)
		})
	}
}

func getCreateArgs(
	tt createClientCredentialsTestCase,
) []string {
	args := []string{}
	args = append(args, "--"+constants.AuthModeFlag, constants.AuthModeDevice)
	args = append(args, "--"+constants.OrganizationFlag, "org-1")
	if tt.input.endpoint != "" {
		args = append(args, "--"+constants.EndpointFlag, tt.input.endpoint)
	}
	if tt.input.dryRun {
		args = append(args, "--"+constants.DryRunFlag)
	}
	return args
}

func getUpdateArgs(
	tt updateClientCredentialTestCase,
) []string {
	args := []string{}
	args = append(args, "--"+constants.AuthModeFlag, constants.AuthModeDevice)
	args = append(args, "--"+constants.OrganizationFlag, "org-1")
	if tt.input.endpoint != "" {
		args = append(args, "--"+constants.EndpointFlag, tt.input.endpoint)
	}
	if tt.input.dryRun {
		args = append(args, "--"+constants.DryRunFlag)
	}
	return args
}

type clientCredentialsEndpointsConfig struct {
	getConfig stubs.StubHTTPPartialGetConfig
	putConfig stubs.StubHTTPPartialPutConfig
}

func getCreateClientCredentialsEndpoints(
	config clientCredentialsEndpointsConfig,
) []stubs.StubHTTPEndpoint {
	endpoints := append(stubs.GetStubAuthEndpoints(), stubs.StubHTTPEndpoint{
		Request: stubs.StubHTTPRequest{
			Method: http.MethodGet,
			URL: auth0admin.Endpoint(
				constants.WorkbenchEndpointClientCredentials + "/" + constants.ClientCredentialDelegate),
			ExpectedHeaders: stubs.StubAuthHeaders,
			ExpectedQuery:   config.getConfig.ExpectedQuery,
		},
		Response: stubs.StubHTTPResponse{
			Status: config.getConfig.ResponseStatus,
			Body:   config.getConfig.ResponseBody,
		},
	})
	return append(endpoints,
		[]stubs.StubHTTPEndpoint{
			{
				Request: stubs.StubHTTPRequest{
					Method: http.MethodPut,
					URL: auth0admin.Endpoint(
						constants.WorkbenchEndpointClientCredentials + "/" + constants.ClientCredentialDelegate),
					ExpectedHeaders: stubs.StubAuthHeaders,
					ExpectedBody:    config.putConfig.ExpectedRequestBody,
				},
				Response: stubs.StubHTTPResponse{
					Status: config.putConfig.ResponseStatus,
					Body:   config.putConfig.ResponseBody,
				},
			},
		}...)
}
