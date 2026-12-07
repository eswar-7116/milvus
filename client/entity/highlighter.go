// Licensed to the LF AI & Data foundation under one
// or more contributor license agreements. See the NOTICE file
// distributed with this work for additional information
// regarding copyright ownership. The ASF licenses this file
// to you under the Apache License, Version 2.0 (the
// "License"); you may not use this file except in compliance
// with the License. You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package entity

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/milvus-io/milvus-proto/go-api/v3/commonpb"
)

// HighlightType is the type of a search highlighter.
type HighlightType commonpb.HighlightType

// Highlighter type constants.
const (
	HighlightTypeLexical  HighlightType = HighlightType(commonpb.HighlightType_Lexical)
	HighlightTypeSemantic HighlightType = HighlightType(commonpb.HighlightType_Semantic)
)

func (t HighlightType) String() string {
	switch t {
	case HighlightTypeLexical:
		return "Lexical"
	case HighlightTypeSemantic:
		return "Semantic"
	default:
		return "Unknown"
	}
}

// HighlightData holds the highlighted fragments and their scores for one hit.
type HighlightData struct {
	Fragments []string
	Scores    []float32
}

// HighlightResult holds the highlighter output for one field. Datas has one
// entry per hit (row) of the enclosing result set.
type HighlightResult struct {
	FieldName string
	Datas     []*HighlightData
}

// Highlighter configures the search highlighter, mirroring pymilvus's
// LexicalHighlighter / SemanticHighlighter and the Java/C++ SDKs.
//
// Type selects lexical or semantic highlighting. Params keys follow the
// server contract:
//
//   - lexical: "pre_tags", "post_tags", "fragment_offset", "fragment_size",
//     "num_of_fragments", "highlight_query", "highlight_search_text"
//   - semantic: "queries", "input_fields", "pre_tags", "post_tags",
//     "threshold", "highlight_only", "model_deployment_id",
//     "max_client_batch_size"
//
// Non-string values are JSON-encoded on the wire, matching pymilvus.
type Highlighter struct {
	Type   HighlightType
	Params map[string]any
}

// NewLexicalHighlighter returns a lexical highlighter. See Highlighter for the
// accepted Params keys.
func NewLexicalHighlighter() *Highlighter {
	return &Highlighter{Type: HighlightTypeLexical}
}

// NewSemanticHighlighter returns a semantic highlighter. queries and
// inputFields are required; see Highlighter for the other accepted Params keys.
func NewSemanticHighlighter(queries, inputFields []string) *Highlighter {
	return &Highlighter{
		Type: HighlightTypeSemantic,
		Params: map[string]any{
			"queries":      queries,
			"input_fields": inputFields,
		},
	}
}

// WithParam adds a single highlighter parameter. Values are JSON-encoded on
// the wire unless they are plain strings.
func (h *Highlighter) WithParam(key string, value any) *Highlighter {
	if h.Params == nil {
		h.Params = make(map[string]any)
	}
	h.Params[key] = value
	return h
}

// ProtoMessage converts the highlighter into its wire representation.
func (h *Highlighter) ProtoMessage() (*commonpb.Highlighter, error) {
	params := make([]*commonpb.KeyValuePair, 0, len(h.Params))
	for key, value := range h.Params {
		var encoded string
		switch v := value.(type) {
		case string:
			encoded = v
		default:
			var buf bytes.Buffer
			enc := json.NewEncoder(&buf)
			// keep < > & as-is, matching pymilvus's json.dumps behavior
			enc.SetEscapeHTML(false)
			if err := enc.Encode(v); err != nil {
				return nil, fmt.Errorf("marshal highlighter param %q: %w", key, err)
			}
			encoded = strings.TrimSuffix(buf.String(), "\n")
		}
		params = append(params, &commonpb.KeyValuePair{Key: key, Value: encoded})
	}
	return &commonpb.Highlighter{
		Type:   commonpb.HighlightType(h.Type),
		Params: params,
	}, nil
}
