//go:build !adk_v26

// Course addition (see CHANGES.md): the test models of the vendored tests need
// Capabilities() on ADK Go v2.9.0. Build tag adk_v29 selects it.

package declarative

import adkmodel "google.golang.org/adk/v2/model"

func (m toolCaller) Capabilities() adkmodel.Capabilities      { return adkmodel.Capabilities{} }
func (p *probeModel) Capabilities() adkmodel.Capabilities     { return adkmodel.Capabilities{} }
func (m *scriptedCaller) Capabilities() adkmodel.Capabilities { return adkmodel.Capabilities{} }
func (m capturingModel) Capabilities() adkmodel.Capabilities  { return adkmodel.Capabilities{} }
