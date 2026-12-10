// Copyright © 2026, SAS Institute Inc., Cary, NC, USA.  All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0

package version

import (
	"context"

	"github.com/sassoftware/wbctl/internal/cmd/flags"
	"github.com/sassoftware/wbctl/internal/constants"
	"github.com/sassoftware/wbctl/internal/i18n"
	"github.com/sassoftware/wbctl/internal/ui"
	"github.com/spf13/afero"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

// Command returns the login Command.
func Command(
	_ context.Context,
	v *viper.Viper,
	_ afero.Fs,
	_ui ui.UI,
) *cobra.Command {
	cmd := &cobra.Command{
		Use:   constants.VersionCommandName,
		Short: i18n.Format(i18n.CmdVersionUsage),
		Long:  i18n.Format(i18n.CmdVersionDescription),
		Args:  cobra.NoArgs,
		RunE:  newVersionFunction(v, _ui),
	}
	flags.AddOutputFlag(cmd)
	return cmd
}
