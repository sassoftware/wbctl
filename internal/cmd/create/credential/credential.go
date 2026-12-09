// Copyright © 2026, SAS Institute Inc., Cary, NC, USA.  All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0

package credential

import (
	"context"
	"errors"

	"github.com/sassoftware/wbctl/internal/cmd/auth"
	"github.com/sassoftware/wbctl/internal/cmd/flags"
	cmdtypes "github.com/sassoftware/wbctl/internal/cmd/types"
	"github.com/sassoftware/wbctl/internal/constants"
	"github.com/sassoftware/wbctl/internal/i18n"
	"github.com/sassoftware/wbctl/internal/services/workbench"
	"github.com/sassoftware/wbctl/internal/types"
	"github.com/sassoftware/wbctl/internal/ui"
	"github.com/sassoftware/wbctl/internal/wbctljson"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// CreateCommand returns the create client-credential Command.
func CreateCommand(
	ctx context.Context,
	v *viper.Viper,
	fsys afero.Fs,
	_ui ui.UI,
) *cobra.Command {
	cmd := &cobra.Command{
		Use:     constants.ClientCredentialsCommandName,
		Aliases: []string{constants.ClientCredentialCommandName},
		Args:    cobra.NoArgs,
		RunE:    newCreateClientCredentialFunction(ctx, v, fsys, _ui),
		Short: i18n.Format(
			i18n.CmdCreateTypeUsage,
			i18n.A{constants.I18nArgTypeKey: cmdtypes.Titler.String(constants.ClientCredentialType)},
		),
		Long: i18n.Format(
			i18n.CmdCreateTypeDescription,
			i18n.A{constants.I18nArgTypeKey: cmdtypes.Titler.String(constants.ClientCredentialType)},
		),
	}
	flags.AddDryRunFlag(cmd)
	return cmd
}

// UpdateCommand returns the update client-credential Command.
func UpdateCommand(
	ctx context.Context,
	v *viper.Viper,
	fsys afero.Fs,
	_ui ui.UI,
) *cobra.Command {
	cmd := &cobra.Command{
		Use:     constants.ClientCredentialsCommandName,
		Aliases: []string{constants.ClientCredentialCommandName},
		Args:    cobra.NoArgs,
		RunE:    newUpdateClientCredentialFunction(ctx, v, fsys, _ui),
		Short: i18n.Format(
			i18n.CmdUpdateTypeUsage,
			i18n.A{constants.I18nArgTypeKey: cmdtypes.Titler.String(constants.ClientCredentialType)},
		),
		Long: i18n.Format(
			i18n.CmdUpdateTypeDescription,
			i18n.A{constants.I18nArgTypeKey: cmdtypes.Titler.String(constants.ClientCredentialType)},
		),
	}
	flags.AddDryRunFlag(cmd)
	return cmd
}

// newCreateClientCredentialFunction creates a new cli.ActionFunc for the
// `create client-credential` command.
func newCreateClientCredentialFunction(
	ctx context.Context,
	v *viper.Viper,
	fsys afero.Fs,
	_ui ui.UI,
) cmdtypes.ActionFunc {
	return func(
		_ *cobra.Command,
		_ []string,
	) error {
		endpoint := v.GetString(constants.EndpointFlag)
		accessToken, csrfToken, err := auth.GetAccessTokens(ctx, v, _ui, fsys)
		if err != nil {
			return err
		}
		svc := workbench.NewWorkbenchService(endpoint, accessToken, csrfToken)
		// We only support creating a single client credential via PUT at this
		// time PUT performs an upsert and will rotate the secret if it exists.
		// Ensure the client does not exist so we don't invalidate a secret
		// being used.
		clientCredentials, err := workbench.GetClientCredentials(ctx, svc, []string{constants.ClientCredentialDelegate}, "")
		if err != nil {
			return err
		}
		if len(clientCredentials) != 0 {
			return errors.New(
				i18n.Format(
					i18n.ClientCredentialExists,
					i18n.A{constants.I18nArgKeyID: constants.ClientCredentialDelegate},
				),
			)
		}
		body := types.ClientCredential{}
		dryRun := v.GetBool(constants.DryRunFlag)
		if dryRun {
			response, err := wbctljson.MakeMarshaler[types.ClientCredential](wbctljson.EditOptions)(body)
			if err == nil {
				_ui.Display(string(response))
			}
			return err
		}
		res, err := workbench.UpsertClientCredential(ctx, svc, constants.ClientCredentialDelegate, types.ClientCredential{})
		if err == nil {
			return workbench.PrintClientCredentials(_ui, accessToken, types.ClientCredentials{res})
		}
		return err
	}
}

// newUpdateClientCredentialFunction creates a new cli.ActionFunc for the
// `update client-credential` command.
func newUpdateClientCredentialFunction(
	ctx context.Context,
	v *viper.Viper,
	fsys afero.Fs,
	_ui ui.UI,
) cmdtypes.ActionFunc {
	return func(
		_ *cobra.Command,
		_ []string,
	) error {
		endpoint := v.GetString(constants.EndpointFlag)
		accessToken, csrfToken, err := auth.GetAccessTokens(ctx, v, _ui, fsys)
		if err != nil {
			return err
		}
		svc := workbench.NewWorkbenchService(endpoint, accessToken, csrfToken)
		// We only support updating a single client credential via PUT at this
		// time PUT performs an upsert and will rotate the secret if it exists.
		body := types.ClientCredential{}
		dryRun := v.GetBool(constants.DryRunFlag)
		if dryRun {
			response, err := wbctljson.MakeMarshaler[types.ClientCredential](wbctljson.EditOptions)(body)
			if err == nil {
				_ui.Display(string(response))
			}
			return err
		}
		res, err := workbench.UpsertClientCredential(ctx, svc, constants.ClientCredentialDelegate, body)
		if err == nil {
			return workbench.PrintClientCredentials(_ui, accessToken, types.ClientCredentials{res})
		}
		return err
	}
}
