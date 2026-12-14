// Package dprint lists the functions that each plugin exposes to dprint.
package dprint

// Cuefmt is the cuefmt plugin.
type Cuefmt struct{}

// GetSharedBytesPtr is exported as get_shared_bytes_ptr.
func (Cuefmt) GetSharedBytesPtr() uint32 { panic(0) }

// ClearSharedBytes is exported as clear_shared_bytes.
func (Cuefmt) ClearSharedBytes(_ uint32) uint32 { panic(0) }

// DprintPluginVersion4 is exported as dprint_plugin_version_4.
func (Cuefmt) DprintPluginVersion4() uint32 { panic(0) }

// GetPluginInfo is exported as get_plugin_info.
func (Cuefmt) GetPluginInfo() uint32 { panic(0) }

// GetLicenseText is exported as get_license_text.
func (Cuefmt) GetLicenseText() uint32 { panic(0) }

// GetConfigFileMatching is exported as get_config_file_matching.
func (Cuefmt) GetConfigFileMatching(_ uint32) uint32 { panic(0) }

// RegisterConfig is exported as register_config.
func (Cuefmt) RegisterConfig(_ uint32) { panic(0) }

// GetResolvedConfig is exported as get_resolved_config.
func (Cuefmt) GetResolvedConfig(_ uint32) uint32 { panic(0) }

// Format is exported as format.
func (Cuefmt) Format(_ uint32) uint32 { panic("not callable") }

// GetFormattedText is exported as get_formatted_text.
func (Cuefmt) GetFormattedText() uint32 { panic(0) }

// GetErrorText is exported as get_error_text.
func (Cuefmt) GetErrorText() uint32 { panic(0) }

// ReleaseConfig is exported as release_config.
func (Cuefmt) ReleaseConfig(_ uint32) { panic(0) }

// GetConfigDiagnostics is exported as get_config_diagnostics.
func (Cuefmt) GetConfigDiagnostics(_ uint32) uint32 { panic(0) }

// SetFilePath is exported as set_file_path.
func (Cuefmt) SetFilePath() { panic(0) }

// SetOverrideConfig is exported as set_override_config.
func (Cuefmt) SetOverrideConfig() { panic(0) }

// Gofmt is the gofmt plugin.
type Gofmt struct{}

// GetSharedBytesPtr is exported as get_shared_bytes_ptr.
func (Gofmt) GetSharedBytesPtr() uint32 { panic(0) }

// ClearSharedBytes is exported as clear_shared_bytes.
func (Gofmt) ClearSharedBytes(_ uint32) uint32 { panic(0) }

// DprintPluginVersion4 is exported as dprint_plugin_version_4.
func (Gofmt) DprintPluginVersion4() uint32 { panic(0) }

// GetPluginInfo is exported as get_plugin_info.
func (Gofmt) GetPluginInfo() uint32 { panic(0) }

// GetLicenseText is exported as get_license_text.
func (Gofmt) GetLicenseText() uint32 { panic(0) }

// GetConfigFileMatching is exported as get_config_file_matching.
func (Gofmt) GetConfigFileMatching(_ uint32) uint32 { panic(0) }

// Format is exported as format.
func (Gofmt) Format(size uint32) uint32 { panic(0) }

// GetFormattedText is exported as get_formatted_text.
func (Gofmt) GetFormattedText() uint32 { panic(0) }

// GetErrorText is exported as get_error_text.
func (Gofmt) GetErrorText() uint32 { panic(0) }

// RegisterConfig is exported as register_config.
func (Gofmt) RegisterConfig(_ uint32) { panic(0) }

// ReleaseConfig is exported as release_config.
func (Gofmt) ReleaseConfig(_ uint32) { panic(0) }

// GetConfigDiagnostics is exported as get_config_diagnostics.
func (Gofmt) GetConfigDiagnostics(_ uint32) uint32 { panic(0) }

// GetResolvedConfig is exported as get_resolved_config.
func (Gofmt) GetResolvedConfig(_ uint32) uint32 { panic(0) }

// SetFilePath is exported as set_file_path.
func (Gofmt) SetFilePath() { panic(0) }

// SetOverrideConfig is exported as set_override_config.
func (Gofmt) SetOverrideConfig() { panic(0) }

// Protofmt is the protofmt plugin.
type Protofmt struct{}

// GetSharedBytesPtr is exported as get_shared_bytes_ptr.
func (Protofmt) GetSharedBytesPtr() uint32 { panic(0) }

// ClearSharedBytes is exported as clear_shared_bytes.
func (Protofmt) ClearSharedBytes(_ uint32) uint32 { panic(0) }

// DprintPluginVersion4 is exported as dprint_plugin_version_4.
func (Protofmt) DprintPluginVersion4() uint32 { panic(0) }

// GetLicenseText is exported as get_license_text.
func (Protofmt) GetLicenseText() uint32 { panic(0) }

// GetConfigFileMatching is exported as get_config_file_matching.
func (Protofmt) GetConfigFileMatching(_ uint32) uint32 { panic(0) }

// Format is exported as format.
func (Protofmt) Format(_ uint32) uint32 { panic(0) }

// GetFormattedText is exported as get_formatted_text.
func (Protofmt) GetFormattedText() uint32 { panic(0) }

// GetErrorText is exported as get_error_text.
func (Protofmt) GetErrorText() uint32 { panic(0) }

// RegisterConfig is exported as register_config.
func (Protofmt) RegisterConfig(_ uint32) { panic(0) }

// ReleaseConfig is exported as release_config.
func (Protofmt) ReleaseConfig(_ uint32) { panic(0) }

// GetConfigDiagnostics is exported as get_config_diagnostics.
func (Protofmt) GetConfigDiagnostics(_ uint32) uint32 { panic(0) }

// GetResolvedConfig is exported as get_resolved_config.
func (Protofmt) GetResolvedConfig(_ uint32) uint32 { panic(0) }

// SetFilePath is exported as set_file_path.
func (Protofmt) SetFilePath() { panic(0) }

// SetOverrideConfig is exported as set_override_config.
func (Protofmt) SetOverrideConfig() { panic(0) }

// Shfmt is the shfmt plugin.
type Shfmt struct{}

// GetSharedBytesPtr is exported as get_shared_bytes_ptr.
func (Shfmt) GetSharedBytesPtr() uint32 { panic(0) }

// ClearSharedBytes is exported as clear_shared_bytes.
func (Shfmt) ClearSharedBytes(_ uint32) uint32 { panic(0) }

// DprintPluginVersion4 is exported as dprint_plugin_version_4.
func (Shfmt) DprintPluginVersion4() uint32 { panic(0) }

// GetPluginInfo is exported as get_plugin_info.
func (Shfmt) GetPluginInfo() uint32 { panic(0) }

// GetLicenseText is exported as get_license_text.
func (Shfmt) GetLicenseText() uint32 { panic(0) }

// GetConfigFileMatching is exported as get_config_file_matching.
func (Shfmt) GetConfigFileMatching(_ uint32) uint32 { panic(0) }

// RegisterConfig is exported as register_config.
func (Shfmt) RegisterConfig(_ uint32) { panic(0) }

// GetResolvedConfig is exported as get_resolved_config.
func (Shfmt) GetResolvedConfig(_ uint32) uint32 { panic(0) }

// Format is exported as format.
func (Shfmt) Format(_ uint32) uint32 { panic(0) }

// GetFormattedText is exported as get_formatted_text.
func (Shfmt) GetFormattedText() uint32 { panic(0) }

// GetErrorText is exported as get_error_text.
func (Shfmt) GetErrorText() uint32 { panic(0) }

// ReleaseConfig is exported as release_config.
func (Shfmt) ReleaseConfig(_ uint32) { panic(0) }

// GetConfigDiagnostics is exported as get_config_diagnostics.
func (Shfmt) GetConfigDiagnostics(_ uint32) uint32 { panic(0) }

// SetFilePath is exported as set_file_path.
func (Shfmt) SetFilePath() { panic(0) }

// SetOverrideConfig is exported as set_override_config.
func (Shfmt) SetOverrideConfig() { panic(0) }

// Tffmt formats Terraform files.
type Tffmt struct{}

// GetSharedBytesPtr is exported as get_shared_bytes_ptr.
func (Tffmt) GetSharedBytesPtr() uint32 { panic(0) }

// ClearSharedBytes is exported as clear_shared_bytes.
func (Tffmt) ClearSharedBytes(_ uint32) uint32 { panic(0) }

// DprintPluginVersion4 is exported as dprint_plugin_version_4.
func (Tffmt) DprintPluginVersion4() uint32 { panic(0) }

// GetPluginInfo is exported as get_plugin_info.
func (Tffmt) GetPluginInfo() uint32 { panic(0) }

// GetLicenseText is exported as get_license_text.
func (Tffmt) GetLicenseText() uint32 { panic(0) }

// GetConfigFileMatching is exported as get_config_file_matching.
func (Tffmt) GetConfigFileMatching(_ uint32) uint32 { panic(0) }

// RegisterConfig is exported as register_config.
func (Tffmt) RegisterConfig(_ uint32) { panic(0) }

// GetResolvedConfig is exported as get_resolved_config.
func (Tffmt) GetResolvedConfig(_ uint32) uint32 { panic(0) }

// Format is exported as format.
func (Tffmt) Format(_ uint32) uint32 { panic(0) }

// GetFormattedText is exported as get_formatted_text.
func (Tffmt) GetFormattedText() uint32 { panic(0) }

// GetErrorText is exported as get_error_text.
func (Tffmt) GetErrorText() uint32 { panic(0) }

// ReleaseConfig is exported as release_config.
func (Tffmt) ReleaseConfig(_ uint32) { panic(0) }

// GetConfigDiagnostics is exported as get_config_diagnostics.
func (Tffmt) GetConfigDiagnostics(_ uint32) uint32 { panic(0) }

// SetFilePath is exported as set_file_path.
func (Tffmt) SetFilePath() { panic(0) }

// SetOverrideConfig is exported as set_override_config.
func (Tffmt) SetOverrideConfig() { panic(0) }

// GetPluginInfo is exported as get_plugin_info.
func (Protofmt) GetPluginInfo() uint32 { panic(0) }

// Ping is new.
func (Tffmt) Ping() uint32 { panic(0) }
