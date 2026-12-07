//go:build !adk_v26

// Course addition (see CHANGES.md). ADK Go v2.9.0 added Capabilities() to
// model.LLM. The default build targets ADK v2.9.0; build against ADK v2.6.0
// (kagent v1.0.1's own pin, where model.Capabilities does not exist) with
// -tags adk_v26, which leaves this file out.

package declarative

import adkmodel "google.golang.org/adk/v2/model"

func (m stubModel) Capabilities() adkmodel.Capabilities { return adkmodel.Capabilities{} }
