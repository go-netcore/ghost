// Copyright (c) 2025 18lii. All rights reserved. Use of this
// source code is governed by Apache-style license that can
// be found in the LICENSE file.

package applicationKeys

const (
	ApplicationNameKey          = "applicationName"
	DefaultConfigurationFileKey = "defaultConfigurationFile"
	StartupAssemblyKey          = "startupAssembly"
	HostingStartupAssembliesKey = "hostingStartupAssemblies"
	DetailedErrorsKey           = "detailedErrors"
	EnvironmentKey              = "environment"
	WebRootKey                  = "webroot"
	ServerUrlsKey               = "urls"
	HttpPortsKey                = "http_ports"
	HttpsPortsKey               = "https_ports"
	ContentRootKey              = "contentRoot"
	PreventHostingStartupKey    = "preventHostingStartup"
	SuppressStatusMessagesKey   = "suppressStatusMessages"
	ShutdownTimeoutKey          = "shutdownTimeoutSeconds"
	StaticWebAssetsKey          = "staticWebAssets"
)

type EnvironmentName bool

func (t EnvironmentName) ToString() string {
	if t {
		return "production"
	} else {
		return "development"
	}
}

const (
	Development EnvironmentName = false
	Production  EnvironmentName = true
)
