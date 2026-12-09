// Copyright © 2026, SAS Institute Inc., Cary, NC, USA.  All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0

package delete_test

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/sassoftware/wbctl/internal/cmd"
	cmddelete "github.com/sassoftware/wbctl/internal/cmd/delete"
	"github.com/sassoftware/wbctl/internal/cmd/flags"
	"github.com/sassoftware/wbctl/internal/constants"
	"github.com/sassoftware/wbctl/internal/postgrest"
	"github.com/sassoftware/wbctl/internal/stubs"
	"github.com/spf13/afero"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/require"
)

const (
	image1ID                   = "image-1"
	image2ID                   = "image-2"
	job1ID                     = "job-1"
	job2ID                     = "job-2"
	snapshot1ID                = "snapshot-1"
	snapshot2ID                = "snapshot-2"
	submission1ID              = "submission-1"
	submission2ID              = "submission-2"
	workbench1ID               = "workbench-1"
	workbench2ID               = "workbench-2"
	workspace1ID               = "workspace-1"
	workspace2ID               = "workspace-2"
	expectedInvalidEndpointErr = "failed to get device token" +
		"\n Caused by:" +
		"\n\t* parse \"a\\nb\": net/url: invalid control character in URL"
)

const (
	expectedImageResolveQuery      = `or=(controller_id.in.(image-1,image-2),name.in.(image-1,image-2))`
	expectedJobResolveQuery        = `or=(name.in.(job-1,job-2))`
	expectedSnapshotResolveQuery   = `or=(controller_id.in.(snapshot-1,snapshot-2),name.in.(snapshot-1,snapshot-2))`
	expectedSubmissionResolveQuery = `or=(controller_id.in.(submission-1,submission-2),` +
		`job_name.in.(submission-1,submission-2))`
	expectedWorkbenchResolveQuery    = `or=(controller_id.in.(workbench-1,workbench-2),name.in.(workbench-1,workbench-2))`
	expectedWorkspaceResolveQueryOne = `or=(controller_id.in.(workspace-1),name.in.(workspace-1))`
	expectedWorkspaceResolveQueryTwo = `or=(controller_id.in.(workspace-1,workspace-2),name.in.(workspace-1,workspace-2))`
	imageResolveResponseBody         = `[{"id":"image-1"},{"id":"image-2"}]`
	jobResolveResponseBody           = `[{"id":"job-1"},{"id":"job-2"}]`
	snapshotResolveResponseBody      = `[{"id":"snapshot-1"},{"id":"snapshot-2"}]`
	submissionResolveResponseBody    = `[{"id":"submission-1"},{"id":"submission-2"}]`
	workbenchResolveResponseBody     = `[{"id":"workbench-1"},{"id":"workbench-2"}]`
	workspaceResolveResponseBodyOne  = `[{"id":"workspace-1"}]`
	workspaceResolveResponseBodyTwo  = `[{"id":"workspace-1"},{"id":"workspace-2"}]`
)

var (
	expectedImageDisplay          = strings.Join([]string{image1ID, image2ID}, "\n")
	expectedJobDisplay            = strings.Join([]string{job1ID, job2ID}, "\n")
	expectedSnapshotDisplay       = strings.Join([]string{snapshot1ID, snapshot2ID}, "\n")
	expectedSubmissionDisplay     = strings.Join([]string{submission1ID, submission2ID}, "\n")
	expectedWorkbenchDisplay      = strings.Join([]string{workbench1ID, workbench2ID}, "\n")
	expectedWorkspaceDisplay      = strings.Join([]string{workspace1ID, workspace2ID}, "\n")
	expectedImageRequestBody      = `{"ids":["` + image1ID + `", "` + image2ID + `"]}`
	expectedJobRequestBody        = `{"ids":["` + job1ID + `", "` + job2ID + `"]}`
	expectedSnapshotRequestBody   = `{"ids":["` + snapshot1ID + `", "` + snapshot2ID + `"]}`
	expectedSubmissionRequestBody = `{"ids":["` + submission1ID + `", "` + submission2ID + `"]}`
	expectedWorkbenchRequestBody  = `{"ids":["` + workbench1ID + `", "` + workbench2ID + `"]}`
	expectedWorkspaceRequestBody  = `{"ids":["` + workspace1ID + `", "` + workspace2ID + `"]}`
	imageResponseBody             = `["` + image1ID + `", "` + image2ID + `"]`
	jobResponseBody               = `["` + job1ID + `", "` + job2ID + `"]`
	snapshotResponseBody          = `["` + snapshot1ID + `", "` + snapshot2ID + `"]`
	submissionResponseBody        = `["` + submission1ID + `", "` + submission2ID + `"]`
	workbenchResponseBody         = `["` + workbench1ID + `", "` + workbench2ID + `"]`
	workspaceResponseBody         = `["` + workspace1ID + `", "` + workspace2ID + `"]`
)

type deleteInput struct {
	endpoint     string
	resourceIDs  []string
	resourceType string
}

type deleteExpected struct {
	err         string
	displays    []string
	warns       []string
	deleteCalls int
}

type deleteTestCase struct {
	name          string
	input         deleteInput
	mockEndpoints []stubs.StubHTTPEndpoint
	expected      deleteExpected
}

func TestDeleteCommand(t *testing.T) {
	tests := []deleteTestCase{
		{
			name: "missing resource ids",
			input: deleteInput{
				resourceType: constants.ImageType,
			},
			mockEndpoints: stubs.GetStubAuthEndpoints(),
			expected: deleteExpected{
				displays: []string{stubs.ExpectedDeviceAuthDisplay},
				err:      "at least one resource ID must be provided for delete",
			},
		},
		{
			name: "delete non-200 from server",
			input: deleteInput{
				resourceType: constants.VolumesType,
				resourceIDs:  []string{workspace1ID},
			},
			mockEndpoints: getDeleteEndpoints(
				postgrest.Endpoint(constants.WorkbenchEndpointWorkspaces),
				stubs.StubHTTPPartialGetConfig{
					ExpectedQuery:  expectedWorkspaceResolveQueryOne,
					ResponseStatus: http.StatusOK,
					ResponseBody:   workspaceResolveResponseBodyOne,
				},
				postgrest.Endpoint(constants.WorkbenchEndpointRPCWorkspaceBulkDelete),
				stubs.StubHTTPPartialPostConfig{
					ExpectedRequestBody: `{"ids":["workspace-1"]}`,
					ResponseStatus:      http.StatusBadRequest,
					ResponseBody:        `error`,
				},
			),
			expected: deleteExpected{
				displays: []string{stubs.ExpectedDeviceAuthDisplay},
				err: "POST ${URL}/postgrest/rpc/workspace_bulk_delete failed\n" +
					" Caused by:\n" +
					"\t* 400 error",
				deleteCalls: 1,
			},
		},
		{
			name: "deletes images by singular type",
			input: deleteInput{
				resourceType: constants.ImageType,
				resourceIDs:  []string{image1ID, image2ID},
			},
			mockEndpoints: getDeleteEndpoints(
				postgrest.Endpoint(constants.WorkbenchEndpointImages),
				stubs.StubHTTPPartialGetConfig{
					ExpectedQuery:  expectedImageResolveQuery,
					ResponseStatus: http.StatusOK,
					ResponseBody:   imageResolveResponseBody,
				},
				postgrest.Endpoint(constants.WorkbenchEndpointRPCImageBulkDelete),
				stubs.StubHTTPPartialPostConfig{
					ExpectedRequestBody: expectedImageRequestBody,
					ResponseStatus:      http.StatusOK,
					ResponseBody:        imageResponseBody,
				},
			),
			expected: deleteExpected{
				displays:    []string{stubs.ExpectedDeviceAuthDisplay, expectedImageDisplay},
				deleteCalls: 1,
			},
		},
		{
			name: "deletes images by plural type",
			input: deleteInput{
				resourceType: constants.ImagesType,
				resourceIDs:  []string{image1ID, image2ID},
			},
			mockEndpoints: getDeleteEndpoints(
				postgrest.Endpoint(constants.WorkbenchEndpointImages),
				stubs.StubHTTPPartialGetConfig{
					ExpectedQuery:  expectedImageResolveQuery,
					ResponseStatus: http.StatusOK,
					ResponseBody:   imageResolveResponseBody,
				},
				postgrest.Endpoint(constants.WorkbenchEndpointRPCImageBulkDelete),
				stubs.StubHTTPPartialPostConfig{
					ExpectedRequestBody: expectedImageRequestBody,
					ResponseStatus:      http.StatusOK,
					ResponseBody:        imageResponseBody,
				},
			),
			expected: deleteExpected{
				displays:    []string{stubs.ExpectedDeviceAuthDisplay, expectedImageDisplay},
				deleteCalls: 1,
			},
		},
		{
			name: "deletes job submissions by singular type",
			input: deleteInput{
				resourceType: constants.JobSubmissionType,
				resourceIDs:  []string{submission1ID, submission2ID},
			},
			mockEndpoints: getDeleteEndpoints(
				postgrest.Endpoint(constants.WorkbenchEndpointJobRuns),
				stubs.StubHTTPPartialGetConfig{
					ExpectedQuery:  expectedSubmissionResolveQuery,
					ResponseStatus: http.StatusOK,
					ResponseBody:   submissionResolveResponseBody,
				},
				postgrest.Endpoint(constants.WorkbenchEndpointRPCJobRunBulkDelete),
				stubs.StubHTTPPartialPostConfig{
					ExpectedRequestBody: expectedSubmissionRequestBody,
					ResponseStatus:      http.StatusOK,
					ResponseBody:        submissionResponseBody,
				},
			),
			expected: deleteExpected{
				displays:    []string{stubs.ExpectedDeviceAuthDisplay, expectedSubmissionDisplay},
				deleteCalls: 1,
			},
		},
		{
			name: "deletes job submissions by plural type",
			input: deleteInput{
				resourceType: constants.JobSubmissionsType,
				resourceIDs:  []string{submission1ID, submission2ID},
			},
			mockEndpoints: getDeleteEndpoints(
				postgrest.Endpoint(constants.WorkbenchEndpointJobRuns),
				stubs.StubHTTPPartialGetConfig{
					ExpectedQuery:  expectedSubmissionResolveQuery,
					ResponseStatus: http.StatusOK,
					ResponseBody:   submissionResolveResponseBody,
				},
				postgrest.Endpoint(constants.WorkbenchEndpointRPCJobRunBulkDelete),
				stubs.StubHTTPPartialPostConfig{
					ExpectedRequestBody: expectedSubmissionRequestBody,
					ResponseStatus:      http.StatusOK,
					ResponseBody:        submissionResponseBody,
				},
			),
			expected: deleteExpected{
				displays:    []string{stubs.ExpectedDeviceAuthDisplay, expectedSubmissionDisplay},
				deleteCalls: 1,
			},
		},
		{
			name: "deletes jobs by singular type",
			input: deleteInput{
				resourceType: constants.JobType,
				resourceIDs:  []string{job1ID, job2ID},
			},
			mockEndpoints: getDeleteEndpoints(
				postgrest.Endpoint(constants.WorkbenchEndpointJobs),
				stubs.StubHTTPPartialGetConfig{
					ExpectedQuery:  expectedJobResolveQuery,
					ResponseStatus: http.StatusOK,
					ResponseBody:   jobResolveResponseBody,
				},
				postgrest.Endpoint(constants.WorkbenchEndpointRPCJobBulkDelete),
				stubs.StubHTTPPartialPostConfig{
					ExpectedRequestBody: expectedJobRequestBody,
					ResponseStatus:      http.StatusOK,
					ResponseBody:        jobResponseBody,
				},
			),
			expected: deleteExpected{
				displays:    []string{stubs.ExpectedDeviceAuthDisplay, expectedJobDisplay},
				deleteCalls: 1,
			},
		},
		{
			name: "deletes jobs by plural type",
			input: deleteInput{
				resourceType: constants.JobsType,
				resourceIDs:  []string{job1ID, job2ID},
			},
			mockEndpoints: getDeleteEndpoints(
				postgrest.Endpoint(constants.WorkbenchEndpointJobs),
				stubs.StubHTTPPartialGetConfig{
					ExpectedQuery:  expectedJobResolveQuery,
					ResponseStatus: http.StatusOK,
					ResponseBody:   jobResolveResponseBody,
				},
				postgrest.Endpoint(constants.WorkbenchEndpointRPCJobBulkDelete),
				stubs.StubHTTPPartialPostConfig{
					ExpectedRequestBody: expectedJobRequestBody,
					ResponseStatus:      http.StatusOK,
					ResponseBody:        jobResponseBody,
				},
			),
			expected: deleteExpected{
				displays:    []string{stubs.ExpectedDeviceAuthDisplay, expectedJobDisplay},
				deleteCalls: 1,
			},
		},
		{
			name: "deletes snapshots by singular type",
			input: deleteInput{
				resourceType: constants.SnapshotType,
				resourceIDs:  []string{snapshot1ID, snapshot2ID},
			},
			mockEndpoints: getDeleteEndpoints(
				postgrest.Endpoint(constants.WorkbenchEndpointSnapshots),
				stubs.StubHTTPPartialGetConfig{
					ExpectedQuery:  expectedSnapshotResolveQuery,
					ResponseStatus: http.StatusOK,
					ResponseBody:   snapshotResolveResponseBody,
				},
				postgrest.Endpoint(constants.WorkbenchEndpointRPCSnapshotBulkDelete),
				stubs.StubHTTPPartialPostConfig{
					ExpectedRequestBody: expectedSnapshotRequestBody,
					ResponseStatus:      http.StatusOK,
					ResponseBody:        snapshotResponseBody,
				},
			),
			expected: deleteExpected{
				displays:    []string{stubs.ExpectedDeviceAuthDisplay, expectedSnapshotDisplay},
				deleteCalls: 1,
			},
		},
		{
			name: "deletes snapshots by plural type",
			input: deleteInput{
				resourceType: constants.SnapshotsType,
				resourceIDs:  []string{snapshot1ID, snapshot2ID},
			},
			mockEndpoints: getDeleteEndpoints(
				postgrest.Endpoint(constants.WorkbenchEndpointSnapshots),
				stubs.StubHTTPPartialGetConfig{
					ExpectedQuery:  expectedSnapshotResolveQuery,
					ResponseStatus: http.StatusOK,
					ResponseBody:   snapshotResolveResponseBody,
				},
				postgrest.Endpoint(constants.WorkbenchEndpointRPCSnapshotBulkDelete),
				stubs.StubHTTPPartialPostConfig{
					ExpectedRequestBody: expectedSnapshotRequestBody,
					ResponseStatus:      http.StatusOK,
					ResponseBody:        snapshotResponseBody,
				},
			),
			expected: deleteExpected{
				displays:    []string{stubs.ExpectedDeviceAuthDisplay, expectedSnapshotDisplay},
				deleteCalls: 1,
			},
		},
		{
			name: "deletes workbenches by singular type",
			input: deleteInput{
				resourceType: constants.WorkbenchType,
				resourceIDs:  []string{workbench1ID, workbench2ID},
			},
			mockEndpoints: getDeleteEndpoints(
				postgrest.Endpoint(constants.WorkbenchEndpointWorkbenches),
				stubs.StubHTTPPartialGetConfig{
					ExpectedQuery:  expectedWorkbenchResolveQuery,
					ResponseStatus: http.StatusOK,
					ResponseBody:   workbenchResolveResponseBody,
				},
				postgrest.Endpoint(constants.WorkbenchEndpointRPCWorkbenchBulkDelete),
				stubs.StubHTTPPartialPostConfig{
					ExpectedRequestBody: expectedWorkbenchRequestBody,
					ResponseStatus:      http.StatusOK,
					ResponseBody:        workbenchResponseBody,
				},
			),
			expected: deleteExpected{
				displays:    []string{stubs.ExpectedDeviceAuthDisplay, expectedWorkbenchDisplay},
				deleteCalls: 1,
			},
		},
		{
			name: "deletes workbenches by plural type",
			input: deleteInput{
				resourceType: constants.WorkbenchesType,
				resourceIDs:  []string{workbench1ID, workbench2ID},
			},
			mockEndpoints: getDeleteEndpoints(
				postgrest.Endpoint(constants.WorkbenchEndpointWorkbenches),
				stubs.StubHTTPPartialGetConfig{
					ExpectedQuery:  expectedWorkbenchResolveQuery,
					ResponseStatus: http.StatusOK,
					ResponseBody:   workbenchResolveResponseBody,
				},
				postgrest.Endpoint(constants.WorkbenchEndpointRPCWorkbenchBulkDelete),
				stubs.StubHTTPPartialPostConfig{
					ExpectedRequestBody: expectedWorkbenchRequestBody,
					ResponseStatus:      http.StatusOK,
					ResponseBody:        workbenchResponseBody,
				},
			),
			expected: deleteExpected{
				displays:    []string{stubs.ExpectedDeviceAuthDisplay, expectedWorkbenchDisplay},
				deleteCalls: 1,
			},
		},
		{
			name: "deletes volumes by singular type",
			input: deleteInput{
				resourceType: constants.VolumeType,
				resourceIDs:  []string{workspace1ID, workspace2ID},
			},
			mockEndpoints: getDeleteEndpoints(
				postgrest.Endpoint(constants.WorkbenchEndpointWorkspaces),
				stubs.StubHTTPPartialGetConfig{
					ExpectedQuery:  expectedWorkspaceResolveQueryTwo,
					ResponseStatus: http.StatusOK,
					ResponseBody:   workspaceResolveResponseBodyTwo,
				},
				postgrest.Endpoint(constants.WorkbenchEndpointRPCWorkspaceBulkDelete),
				stubs.StubHTTPPartialPostConfig{
					ExpectedRequestBody: expectedWorkspaceRequestBody,
					ResponseStatus:      http.StatusOK,
					ResponseBody:        workspaceResponseBody,
				},
			),
			expected: deleteExpected{
				displays:    []string{stubs.ExpectedDeviceAuthDisplay, expectedWorkspaceDisplay},
				deleteCalls: 1,
			},
		},
		{
			name: "deletes volumes by plural type",
			input: deleteInput{
				resourceType: constants.VolumesType,
				resourceIDs:  []string{workspace1ID, workspace2ID},
			},
			mockEndpoints: getDeleteEndpoints(
				postgrest.Endpoint(constants.WorkbenchEndpointWorkspaces),
				stubs.StubHTTPPartialGetConfig{
					ExpectedQuery:  expectedWorkspaceResolveQueryTwo,
					ResponseStatus: http.StatusOK,
					ResponseBody:   workspaceResolveResponseBodyTwo,
				},
				postgrest.Endpoint(constants.WorkbenchEndpointRPCWorkspaceBulkDelete),
				stubs.StubHTTPPartialPostConfig{
					ExpectedRequestBody: expectedWorkspaceRequestBody,
					ResponseStatus:      http.StatusOK,
					ResponseBody:        workspaceResponseBody,
				},
			),
			expected: deleteExpected{
				displays:    []string{stubs.ExpectedDeviceAuthDisplay, expectedWorkspaceDisplay},
				deleteCalls: 1,
			},
		},
		{
			name: "invalid endpoint",
			input: deleteInput{
				resourceType: constants.VolumeType,
				resourceIDs:  []string{workbench1ID, workbench2ID},
				endpoint:     "a\nb",
			},
			expected: deleteExpected{
				err: expectedInvalidEndpointErr,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			srv, hitCounts := stubs.NewStubHTTPServer(t, tt.mockEndpoints)
			defer srv.Close()

			stubUI := &stubs.StubUI{}
			if tt.input.endpoint == "" {
				tt.input.endpoint = srv.URL
			}
			v := viper.New()
			mockCmd := cmddelete.Command(context.Background(), v, afero.NewMemMapFs(), stubUI)
			cmd.AddRootFlags(v, mockCmd)
			mockCmd.SetArgs(getDeleteArgs(tt))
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
			require.Empty(t, stubUI.Tables)
			require.Equal(
				t,
				tt.expected.deleteCalls,
				hitCounts.CountPrefix("POST"+constants.PostgrestAPIEndpoint),
				"delete calls",
			)
		})
	}
}

func TestSupportedResourceTypes(t *testing.T) {
	actual := cmddelete.SupportedResourceTypes()

	require.Equal(t, []string{
		constants.ImagesType,
		constants.JobsType,
		constants.JobSubmissionsType,
		constants.SnapshotsType,
		constants.VolumesType,
		constants.WorkbenchesType,
	}, actual)
}

func getDeleteArgs(
	tt deleteTestCase,
) []string {
	args := []string{tt.input.resourceType}
	args = append(args, "--"+constants.AuthModeFlag, constants.AuthModeDevice)
	args = append(args, "--"+constants.OrganizationFlag, "org-1")
	if tt.input.endpoint != "" {
		args = append(args, "--"+constants.EndpointFlag, tt.input.endpoint)
	}
	args = append(args, tt.input.resourceIDs...)
	return args
}

func getDeleteEndpoints(
	resolveEndpoint string,
	resolveConfig stubs.StubHTTPPartialGetConfig,
	urlUnderTest string,
	config ...stubs.StubHTTPPartialPostConfig,
) []stubs.StubHTTPEndpoint {
	endpoints := append(stubs.GetStubAuthEndpoints(), stubs.StubHTTPEndpoint{
		Request: stubs.StubHTTPRequest{
			Method:          http.MethodGet,
			URL:             resolveEndpoint,
			ExpectedHeaders: stubs.StubAuthHeaders,
			ExpectedQuery:   resolveConfig.ExpectedQuery,
		},
		Response: stubs.StubHTTPResponse{
			Status: resolveConfig.ResponseStatus,
			Body:   resolveConfig.ResponseBody,
		},
	})
	for _, cfg := range config {
		endpoints = append(endpoints,
			stubs.StubHTTPEndpoint{
				Request: stubs.StubHTTPRequest{
					Method:          http.MethodPost,
					URL:             urlUnderTest,
					ExpectedHeaders: stubs.StubAuthHeaders,
					ExpectedBody:    cfg.ExpectedRequestBody,
				},
				Response: stubs.StubHTTPResponse{
					Status: cfg.ResponseStatus,
					Body:   cfg.ResponseBody,
				},
			})
	}
	return endpoints
}
