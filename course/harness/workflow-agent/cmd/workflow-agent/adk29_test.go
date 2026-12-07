//go:build !adk_v26

// Course addition (see CHANGES.md): ADK Go v2.9.0 needs Capabilities() on models. Not built with -tags adk_v26 (ADK v2.6.0 has no such type).

package main

import adkmodel "google.golang.org/adk/v2/model"

func (m *scriptedModel) Capabilities() adkmodel.Capabilities { return adkmodel.Capabilities{} }
