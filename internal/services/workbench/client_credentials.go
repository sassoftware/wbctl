// Copyright © 2026, SAS Institute Inc., Cary, NC, USA.  All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0

package workbench

import (
	"context"
	"maps"
	"net/url"
	"slices"
	"strings"

	"github.com/sassoftware/sas-ggdk/pkg/result"
	"github.com/sassoftware/wbctl/internal/auth0admin"
	"github.com/sassoftware/wbctl/internal/constants"
	"github.com/sassoftware/wbctl/internal/logutil"
	"github.com/sassoftware/wbctl/internal/types"
	"github.com/sassoftware/wbctl/internal/ui"
)

// GetClientCredentials gets the current client credentials of the logged in
// user (if any).
func GetClientCredentials(
	ctx context.Context,
	s *WorkbenchService,
	args []string,
	sortSpec string,
) (types.ClientCredentials, error) {
	logutil.GetLogger().Info("getting cilent-credentials", "args", args, "sort", sortSpec)
	// When auth0Admin supports a list endpoint then use it. For now, uniqueify
	// and iterate.
	args = unique(args)
	if len(args) == 0 {
		// Without a list endpoint and only one credential supported, get the
		// credential delegate.
		args = []string{constants.ClientCredentialDelegate}
	}
	results := make(types.ClientCredentials, 0, len(args))
	for _, arg := range args {
		myCredentialsURL := constants.WorkbenchEndpointClientCredentials + "/" + arg
		cred, err := result.Split(Get[types.ClientCredential](
			ctx, s, auth0admin.Endpoint(myCredentialsURL), url.Values{}))
		// Ignore not found errors.
		if err != nil {
			if strings.Contains(err.Error(), "404") {
				continue
			}
			return nil, err
		}
		results = append(results, cred)
	}
	return results, nil
}

func unique(args []string) []string {
	seen := map[string]struct{}{}
	for _, arg := range args {
		seen[arg] = struct{}{}
	}
	return slices.Collect(maps.Keys(seen))
}

// DeleteClientCredentials deletes the jobs with the given ids/names.
func DeleteClientCredentials(ctx context.Context, s *WorkbenchService, args []string) ([]string, error) {
	logutil.GetLogger().Info("deleting client credentials", "args", args)
	deletedCredentialIDs := make([]string, 0, len(args))
	for _, arg := range args {
		credentialsURL := constants.WorkbenchEndpointClientCredentials + "/" + arg
		err := Delete(
			ctx,
			s,
			auth0admin.Endpoint(credentialsURL),
		)
		if err != nil {
			return nil, err
		}
		deletedCredentialIDs = append(deletedCredentialIDs, arg)
	}
	return deletedCredentialIDs, nil
}

// UpsertClientCredential creates or updates the given types.ClientCredential.
func UpsertClientCredential(
	ctx context.Context,
	s *WorkbenchService,
	id string,
	body types.ClientCredential,
) (types.ClientCredential, error) {
	logutil.GetLogger().Info("updating client credentials", "id", id, "body", body)
	credentialsURL := constants.WorkbenchEndpointClientCredentials + "/" + id
	return result.Split(Put[types.ClientCredential](
		ctx,
		s,
		auth0admin.Endpoint(credentialsURL),
		body,
	))
}

var clientCredentialHeaders = []string{
	constants.TableLabelID,
	constants.TableLabelSecret,
}

func clientCredentialRow(resource types.ClientCredential) []string {
	return []string{
		resource.ID,
		resource.Secret,
	}
}

// PrintClientCredentials returns a function that prints the given client credentials.
func PrintClientCredentials(_ui ui.UI, _ string, resources types.ClientCredentials) error {
	tbl := _ui.Table(clientCredentialHeaders)
	for _, resource := range resources {
		tbl.Add(clientCredentialRow(resource)...)
	}
	tbl.Print()
	return nil
}
