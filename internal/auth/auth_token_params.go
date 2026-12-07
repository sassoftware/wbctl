// Copyright © 2026, SAS Institute Inc., Cary, NC, USA.  All Rights Reserved.
// SPDX-License-Identifier: Apache-2.0

package auth

import (
	"strings"

	"github.com/sassoftware/wbctl/internal/constants"
)

// GetAccessTokenParams collects the inputs to GetAccessToken in a struct so
// they can be addressed by name.
type GetAccessTokenParams struct {
	AuthMode             string `json:"authMode,omitempty"`
	ClientID             string `json:"clientID,omitempty"`
	ClientSecret         string `json:"-"`
	ControlPlaneEndpoint string `json:"endpoint,omitempty"`
	IgnoreTokenCache     bool   `json:"ignoreTokenCache,omitempty"`
	IngressHost          string `json:"ingressHost,omitempty"`
	NoListen             bool   `json:"noListen,omitempty"`
	Organization         string `json:"organization,omitempty"`
}

// NormalizedAuthMode returns the normalized auth mode. If specified, honor the
// explicit auth mode. Otherwise, return client-credentials if client-id or
// client-secret is specified and device if neither client-id nor client-secret
// is not specified.
func (p *GetAccessTokenParams) NormalizedAuthMode() string {
	authMode := strings.ToLower(strings.TrimSpace(p.AuthMode))
	if authMode == "" {
		if p.ClientID != "" || p.ClientSecret != "" {
			return constants.AuthModeClientCredentials
		}
		return constants.AuthModeDevice
	}
	return authMode
}
