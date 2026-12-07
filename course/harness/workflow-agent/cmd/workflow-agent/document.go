package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"strings"
)

// Environment variables the harness reads. All are literals in Harness.spec.env.
const (
	envDocumentPath  = "WORKFLOW_DOCUMENT"        // file path of the document
	envDocumentYAML  = "WORKFLOW_DOCUMENT_YAML"   // the document itself, inline
	envDocumentSHA   = "WORKFLOW_DOCUMENT_SHA256" // optional hex digest the document must match
	envEnableBash    = "WORKFLOW_ENABLE_BASH"     // "true" registers the bash harness tool
	envStubModel     = "WORKFLOW_STUB_MODEL"      // "true" answers every model name with the offline stub
	envOpenAIBaseURL = "OPENAI_BASE_URL"          // OpenAI-compatible endpoint when the config has no model

	// defaultDocumentPath is where a document baked into the image lives.
	defaultDocumentPath = "/etc/workflow/agent-system.yaml"
	// documentMarker identifies an AgentSystem document inside the delivered instruction.
	documentMarker = "adk.declarative/"
)

// Document is the AgentSystem document and where it came from.
type Document struct {
	Data   []byte
	Source string
}

// SHA256 returns the hex digest of the document, for the startup log.
func (d Document) SHA256() string {
	sum := sha256.Sum256(d.Data)
	return hex.EncodeToString(sum[:])
}

// resolveDocument finds the document in this order and stops at the first hit.
// The most deliberate source wins, the image default is the fallback:
//
//  1. WORKFLOW_DOCUMENT, a file path inside the image (the image can carry
//     several documents, see the Dockerfile). It must exist: a path that was
//     asked for and is missing is an error, not a fallback.
//  2. WORKFLOW_DOCUMENT_YAML, the document inline in an env var (at most 32,768
//     characters per value on Substrate).
//  3. The agent instruction in the delivered config, when it holds a document.
//     AgentTemplate.systemPrompt or systemPromptFrom (a ConfigMap key) lands
//     there verbatim as long as promptTemplate is not set. An ordinary prose
//     instruction does not contain the document marker and is ignored.
//  4. defaultDocumentPath, the file baked into the image at build time.
func resolveDocument(getenv func(string) string, readFile func(string) ([]byte, error), instruction string) (Document, error) {
	if path := getenv(envDocumentPath); path != "" {
		data, err := readFile(path)
		if err != nil {
			return Document{}, fmt.Errorf("%s=%s: %w", envDocumentPath, path, err)
		}
		return Document{Data: data, Source: "file " + path}, nil
	}
	if inline := getenv(envDocumentYAML); inline != "" {
		return Document{Data: []byte(inline), Source: "env " + envDocumentYAML}, nil
	}
	if strings.Contains(instruction, documentMarker) {
		return Document{Data: []byte(instruction), Source: "agent instruction (AgentTemplate systemPrompt or systemPromptFrom)"}, nil
	}
	data, err := readFile(defaultDocumentPath)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return Document{}, fmt.Errorf("no workflow document: bake one at %s, set %s or %s, or put the document in the AgentTemplate systemPromptFrom",
				defaultDocumentPath, envDocumentPath, envDocumentYAML)
		}
		return Document{}, fmt.Errorf("%s: %w", defaultDocumentPath, err)
	}
	return Document{Data: data, Source: "file " + defaultDocumentPath}, nil
}
