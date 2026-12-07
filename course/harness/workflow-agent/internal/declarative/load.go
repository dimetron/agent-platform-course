package declarative

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"

	"sigs.k8s.io/yaml"
)

// Parse decodes and validates an AgentSystem document. Unknown fields are
// errors so that a misspelled key cannot silently change behavior.
//
// Documents that use node types added with Registry.RegisterNodeType must be
// parsed with Registry.Parse instead.
func Parse(data []byte) (*Spec, error) {
	spec, err := decode(data)
	if err != nil {
		return nil, err
	}
	if err := Validate(spec); err != nil {
		return nil, err
	}
	return spec, nil
}

func decode(data []byte) (*Spec, error) {
	var spec Spec
	if err := yaml.UnmarshalStrict(data, &spec); err != nil {
		return nil, fmt.Errorf("failed to decode %s document: %w", KindAgentSystem, err)
	}
	return &spec, nil
}

// ParseDocument decodes a document delivered by the course harness and
// validates it against r. When wantSHA256 is not empty the document must hash
// to it, so a truncated or swapped delivery fails loudly instead of running
// different behavior. (Course change: this replaces Registry.ParseConfig,
// which needs the branch's ADKWorkflowConfig proto message. See CHANGES.md.)
func (r *Registry) ParseDocument(data []byte, wantSHA256 string) (*Spec, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("workflow document is empty")
	}
	if wantSHA256 != "" {
		sum := sha256.Sum256(data)
		if got := hex.EncodeToString(sum[:]); got != wantSHA256 {
			return nil, fmt.Errorf("workflow document digest %s does not match the expected digest %s", got, wantSHA256)
		}
	}
	return r.Parse(data)
}
