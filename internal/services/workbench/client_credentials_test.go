// Copyright © 2026, SAS Institute Inc., Cary, NC, USA.  All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0

package workbench_test

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"testing"

	"github.com/sassoftware/wbctl/internal/auth0admin"
	"github.com/sassoftware/wbctl/internal/constants"
	"github.com/sassoftware/wbctl/internal/services/workbench"
	"github.com/sassoftware/wbctl/internal/stubs"
	"github.com/sassoftware/wbctl/internal/types"
	"github.com/stretchr/testify/require"
)

const (
	clientCredentialsEmptyResourcesJSON = `[]`

	// nolint: gosec
	clientCredentialsGetOneResponseJSON = `
  {
    "id": "credential-1",
    "secret": "secret one"
  }
`
	// nolint: gosec
	clientCredentialsOneResourceJSON = `
[
  {
    "id": "credential-1",
    "secret": "secret one"
  }
]
`
	// nolint: gosec
	clientCredentialsTwoResourceJSON = `
[
  {
    "id": "credential-1",
    "secret": "secret one"
  },
  {
    "id": "credential-2",
    "secret": "secret two"
  }
]
`
	// nolint: gosec
	expectedClientCredentialsEmptyTable = "ID\tSECRET"
	// nolint: gosec
	expectedClientCredentialsOneRowTable = "ID\tSECRET\ncredential-1\tsecret one"
	// nolint: gosec
	expectedClientCredentialsTwoRowsTable = "ID\tSECRET\ncredential-1\tsecret one\ncredential-2\tsecret two"
)

var (
	expectedResponseOneClientCredential = types.ClientCredentials{
		{ID: "credential-1", Secret: "secret one"},
	}
	expectedResponseTwoClientCredential = types.ClientCredentials{
		{ID: "credential-1", Secret: "secret one"},
		{ID: "credential-1", Secret: "secret one"},
	}
)

func TestGetClientCredential(t *testing.T) {
	tests := []getTestCase[types.ClientCredentials]{
		{
			name:    "get credentials success without ids query",
			request: getRequest{},
			mockEndpoints: getClientCredentialsGetEndpoints(
				[]string{constants.ClientCredentialDelegate},
				http.StatusOK,
				clientCredentialsGetOneResponseJSON,
			),
			expected: getExpected[types.ClientCredentials]{
				result: expectedResponseOneClientCredential,
			},
		},
		{
			name: "get credentials success with ids query",
			request: getRequest{
				ids: []string{
					"00000000-0000-0000-0000-000000000000",
					"00000000-0000-0000-0000-000000000000",
					"00000000-0000-0000-0000-000000000002",
				},
			},
			mockEndpoints: getClientCredentialsGetEndpoints(
				[]string{"00000000-0000-0000-0000-000000000000", "00000000-0000-0000-0000-000000000002"},
				http.StatusOK,
				clientCredentialsGetOneResponseJSON,
			),
			expected: getExpected[types.ClientCredentials]{
				result: expectedResponseTwoClientCredential,
			},
		},
		{
			name: "get credentials success ignore not found",
			request: getRequest{
				ids: []string{constants.ClientCredentialDelegate},
			},
			mockEndpoints: getClientCredentialsGetEndpoints(
				[]string{constants.ClientCredentialDelegate},
				http.StatusNotFound,
				clientCredentialsGetOneResponseJSON,
			),
			expected: getExpected[types.ClientCredentials]{
				result: types.ClientCredentials{},
			},
		},
		{
			name:    "get credentials failure",
			request: getRequest{},
			mockEndpoints: getClientCredentialsGetEndpoints(
				[]string{constants.ClientCredentialDelegate},
				http.StatusInternalServerError,
				"internal server error",
			),
			expected: getExpected[types.ClientCredentials]{
				err: "GET ${URL}/auth0Admin/userM2MClients/@myDefaultM2MClient failed\n" +
					" Caused by:\n" +
					"\t* 500 internal server error",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, _ := stubs.NewStubHTTPServer(t, tt.mockEndpoints)
			defer srv.Close()
			svc := workbench.NewWorkbenchService(srv.URL, "access-token", "csrf-token")

			actual, err := workbench.GetClientCredentials(context.Background(), svc, tt.request.ids, tt.request.sort)
			if tt.expected.err != "" {
				require.EqualError(t, err, strings.ReplaceAll(tt.expected.err, "${URL}", srv.URL))
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.expected.result, actual)
		})
	}
}

func TestDeleteClientCredential(t *testing.T) {
	tests := []deleteTestCase{
		{
			name: "delete client credentials success",
			request: deleteRequest{
				ids: []string{constants.ClientCredentialDelegate},
			},
			mockEndpoints: getClientCredentialsDeleteEndpoints(
				[]string{constants.ClientCredentialDelegate},
				http.StatusOK,
				"",
			),
			expected: deleteExpected{
				result: []string{constants.ClientCredentialDelegate},
			},
		},
		{
			name: "delete client credentials non-200 from server",
			request: deleteRequest{
				ids: []string{constants.ClientCredentialDelegate},
			},
			mockEndpoints: getClientCredentialsDeleteEndpoints(
				[]string{constants.ClientCredentialDelegate},
				http.StatusUnauthorized,
				"unauthorized",
			),
			expected: deleteExpected{
				err: "DELETE ${URL}/auth0Admin/userM2MClients/@myDefaultM2MClient failed\n" +
					" Caused by:\n" +
					"\t* 401 unauthorized",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, _ := stubs.NewStubHTTPServer(t, tt.mockEndpoints)
			defer srv.Close()
			svc := workbench.NewWorkbenchService(srv.URL, "access-token", "csrf-token")

			actual, err := workbench.DeleteClientCredentials(context.Background(), svc, tt.request.ids)
			if tt.expected.err != "" {
				require.EqualError(t, err, strings.ReplaceAll(tt.expected.err, "${URL}", srv.URL))
				return
			}

			require.NoError(t, err)
			require.Equal(t, tt.expected.result, actual)
		})
	}
}

type upsertRequest[T any] struct {
	id   string
	body T
}

type upsertExpected[T any] struct {
	err    string
	result T
}

type upsertTestCase[T any] struct {
	name          string
	request       upsertRequest[T]
	mockEndpoints []stubs.StubHTTPEndpoint
	expected      upsertExpected[T]
}

func TestUpsertClientCredential(t *testing.T) {
	tests := []upsertTestCase[types.ClientCredential]{
		{
			name: "upsert client credentials success",
			request: upsertRequest[types.ClientCredential]{
				id:   constants.ClientCredentialDelegate,
				body: types.ClientCredential{},
			},
			mockEndpoints: getClientCredentialsUpsertEndpoints(
				[]string{constants.ClientCredentialDelegate},
				"{}",
				http.StatusOK,
				clientCredentialsGetOneResponseJSON,
			),
			expected: upsertExpected[types.ClientCredential]{
				result: expectedResponseOneClientCredential[0],
			},
		},
		{
			name: "upsert client credentials non-200 from server",
			request: upsertRequest[types.ClientCredential]{
				id:   constants.ClientCredentialDelegate,
				body: types.ClientCredential{},
			},
			mockEndpoints: getClientCredentialsUpsertEndpoints(
				[]string{constants.ClientCredentialDelegate},
				"{}",
				http.StatusUnauthorized,
				"unauthorized",
			),
			expected: upsertExpected[types.ClientCredential]{
				err: "PUT ${URL}/auth0Admin/userM2MClients/@myDefaultM2MClient failed\n" +
					" Caused by:\n" +
					"\t* 401 unauthorized",
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, _ := stubs.NewStubHTTPServer(t, tt.mockEndpoints)
			defer srv.Close()
			svc := workbench.NewWorkbenchService(srv.URL, "access-token", "csrf-token")

			actual, err := workbench.UpsertClientCredential(context.Background(), svc, tt.request.id, tt.request.body)
			if tt.expected.err != "" {
				require.EqualError(t, err, strings.ReplaceAll(tt.expected.err, "${URL}", srv.URL))
				return
			}
			require.NoError(t, err)
			require.Equal(t, tt.expected.result, actual)
		})
	}
}

func TestPrintClientCredential(t *testing.T) {
	tests := []struct {
		name               string
		resourcesJSON      string
		expectedTableCount int
		expectedTable      string
		expectedPrintCalls int
	}{
		{
			name:               "print client credential empty resources",
			resourcesJSON:      clientCredentialsEmptyResourcesJSON,
			expectedTableCount: 1,
			expectedTable:      expectedClientCredentialsEmptyTable,
			expectedPrintCalls: 1,
		},
		{
			name:               "print client credentials one resource",
			resourcesJSON:      clientCredentialsOneResourceJSON,
			expectedTableCount: 1,
			expectedTable:      expectedClientCredentialsOneRowTable,
			expectedPrintCalls: 1,
		},
		{
			name:               "print jobs prints two resources with non-admin token",
			resourcesJSON:      clientCredentialsTwoResourceJSON,
			expectedTableCount: 1,
			expectedTable:      expectedClientCredentialsTwoRowsTable,
			expectedPrintCalls: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var resources types.ClientCredentials
			err := json.Unmarshal([]byte(tt.resourcesJSON), &resources)
			require.NoError(t, err)

			u := &stubs.StubUI{}
			err = workbench.PrintClientCredentials(u, "token", resources)
			require.NoError(t, err)

			require.Len(t, u.Tables, tt.expectedTableCount)
			tbl := u.Tables[0]
			require.Equal(t, tt.expectedTable, tbl.String())
			require.Equal(t, tt.expectedPrintCalls, tbl.PrintCalls)
		})
	}
}

func getClientCredentialsGetEndpoints(
	expectedIDs []string,
	responseStatus int,
	responseBody string,
) []stubs.StubHTTPEndpoint {
	endpoints := make([]stubs.StubHTTPEndpoint, 0, len(expectedIDs))
	for _, id := range expectedIDs {
		endpoints = append(endpoints, stubs.StubHTTPEndpoint{
			Request: stubs.StubHTTPRequest{
				Method:          http.MethodGet,
				URL:             auth0admin.Endpoint(constants.WorkbenchEndpointClientCredentials + "/" + id),
				ExpectedHeaders: authHeaders,
			},
			Response: stubs.StubHTTPResponse{
				Status: responseStatus,
				Body:   responseBody,
			},
		})
	}
	return endpoints
}

func getClientCredentialsDeleteEndpoints(
	expectedIDs []string,
	responseStatus int,
	responseBody string,
) []stubs.StubHTTPEndpoint {
	endpoints := make([]stubs.StubHTTPEndpoint, 0, len(expectedIDs))
	for _, id := range expectedIDs {
		endpoints = append(endpoints, stubs.StubHTTPEndpoint{
			Request: stubs.StubHTTPRequest{
				Method:          http.MethodDelete,
				URL:             auth0admin.Endpoint(constants.WorkbenchEndpointClientCredentials + "/" + id),
				ExpectedHeaders: authHeaders,
			},
			Response: stubs.StubHTTPResponse{
				Status: responseStatus,
				Body:   responseBody,
			},
		})
	}
	return endpoints
}

func getClientCredentialsUpsertEndpoints(
	expectedIDs []string,
	requestBody string,
	responseStatus int,
	responseBody string,
) []stubs.StubHTTPEndpoint {
	endpoints := make([]stubs.StubHTTPEndpoint, 0, len(expectedIDs))
	for _, id := range expectedIDs {
		endpoints = append(endpoints, stubs.StubHTTPEndpoint{
			Request: stubs.StubHTTPRequest{
				Method:          http.MethodPut,
				URL:             auth0admin.Endpoint(constants.WorkbenchEndpointClientCredentials + "/" + id),
				ExpectedHeaders: authHeaders,
				ExpectedBody:    requestBody,
			},
			Response: stubs.StubHTTPResponse{
				Status: responseStatus,
				Body:   responseBody,
			},
		})
	}
	return endpoints
}
