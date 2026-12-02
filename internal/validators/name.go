// Copyright © 2026, SAS Institute Inc., Cary, NC, USA.  All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0

package validators

import (
	"errors"
	"regexp"

	"github.com/sassoftware/wbctl/internal/constants"
	"github.com/sassoftware/wbctl/internal/i18n"
)

// nameRegexp matches the same names accepted by the UI.
var nameRegexp = regexp.MustCompile(`^[A-Za-z0-9_-]+$`)

// ValidateName returns an error if name contains characters that are not
// accepted by the UI. Names may only contain alphanumeric characters,
// underscores, and hyphens. An empty name is also rejected.
func ValidateName(name string) error {
	if nameRegexp.MatchString(name) {
		return nil
	}
	return errors.New(i18n.Format(
		i18n.InvalidName,
		i18n.A{constants.I18nArgKeyName: name},
	))
}
