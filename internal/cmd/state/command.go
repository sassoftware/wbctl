// Copyright © 2026, SAS Institute Inc., Cary, NC, USA.  All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0

package state

import (
	"context"

	"github.com/sassoftware/wbctl/internal/cmd/cancel"
	"github.com/sassoftware/wbctl/internal/cmd/create/job_submission"
	"github.com/sassoftware/wbctl/internal/cmd/types"
	"github.com/sassoftware/wbctl/internal/constants"
	"github.com/sassoftware/wbctl/internal/i18n"
	"github.com/sassoftware/wbctl/internal/ui"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// StopCommand returns the stop Command.
func StopCommand(
	ctx context.Context,
	v *viper.Viper,
	fsys afero.Fs,
	_ui ui.UI,
) *cobra.Command {
	cmd := &cobra.Command{
		Use:   constants.StopCommandName,
		Short: i18n.Format(i18n.CmdStopUsage),
		Long:  i18n.Format(i18n.CmdStopDescription),
		Args:  cobra.NoArgs,
	}
	cmd.AddCommand(getStopSubcommands(ctx, v, fsys, _ui)...)
	return cmd
}

// StartCommand returns the start Command.
func StartCommand(
	ctx context.Context,
	v *viper.Viper,
	fsys afero.Fs,
	_ui ui.UI,
) *cobra.Command {
	cmd := &cobra.Command{
		Use:   constants.StartCommandName,
		Short: i18n.Format(i18n.CmdStartUsage),
		Long:  i18n.Format(i18n.CmdStartDescription),
		Args:  cobra.NoArgs,
	}
	cmd.AddCommand(getStartSubcommands(ctx, v, fsys, _ui)...)
	return cmd
}

func getStopSubcommands(
	ctx context.Context,
	v *viper.Viper,
	fsys afero.Fs,
	_ui ui.UI,
) []*cobra.Command {
	return []*cobra.Command{
		StopWorkbenchesCommand(ctx, v, fsys, _ui),
		cancel.CancelJobSubmissionCommand(ctx, v, fsys, _ui),
	}
}

// StopWorkbenchesCommand returns the stop workbenches command.
// nolint:revive
func StopWorkbenchesCommand(
	ctx context.Context,
	v *viper.Viper,
	fsys afero.Fs,
	_ui ui.UI,
) *cobra.Command {
	return &cobra.Command{
		Use:     constants.WorkbenchesCommandName,
		Aliases: []string{constants.WorkbenchCommandName},
		Args:    cobra.MinimumNArgs(1),
		RunE:    newUpdateStateFunction(ctx, v, fsys, _ui, constants.WorkbenchType, constants.DesiredStateStopped),
		Short: i18n.Format(
			i18n.CmdStopTypeUsage,
			i18n.A{constants.I18nArgTypeKey: types.Titler.String(constants.WorkbenchType)},
		),
		Long: i18n.Format(
			i18n.CmdStopTypeDescription,
			i18n.A{constants.I18nArgTypeKey: types.Titler.String(constants.WorkbenchType)},
		),
	}
}

func getStartSubcommands(
	ctx context.Context,
	v *viper.Viper,
	fsys afero.Fs,
	_ui ui.UI,
) []*cobra.Command {
	return []*cobra.Command{
		StartWorkbenchesCommand(ctx, v, fsys, _ui),
		job_submission.StartCommand(ctx, v, fsys, _ui),
	}
}

// StartWorkbenchesCommand returns the start workbenches command.
// nolint:revive
func StartWorkbenchesCommand(
	ctx context.Context,
	v *viper.Viper,
	fsys afero.Fs,
	_ui ui.UI,
) *cobra.Command {
	return &cobra.Command{
		Use:     constants.WorkbenchesCommandName,
		Aliases: []string{constants.WorkbenchCommandName},
		Args:    cobra.MinimumNArgs(1),
		RunE:    newUpdateStateFunction(ctx, v, fsys, _ui, constants.WorkbenchType, constants.DesiredStateRunning),
		Short: i18n.Format(
			i18n.CmdStartTypeUsage,
			i18n.A{constants.I18nArgTypeKey: types.Titler.String(constants.WorkbenchType)},
		),
		Long: i18n.Format(
			i18n.CmdStartTypeDescription,
			i18n.A{constants.I18nArgTypeKey: types.Titler.String(constants.WorkbenchType)},
		),
	}
}
