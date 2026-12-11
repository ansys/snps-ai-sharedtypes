// Copyright (C) 2025 - 2026 ANSYS, Inc. and/or its affiliates.
// SPDX-License-Identifier: MIT
//
//
// Permission is hereby granted, free of charge, to any person obtaining a copy
// of this software and associated documentation files (the "Software"), to deal
// in the Software without restriction, including without limitation the rights
// to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
// copies of the Software, and to permit persons to whom the Software is
// furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included in all
// copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
// IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
// FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
// AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
// LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
// OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
// SOFTWARE.

package apierror

import (
	"encoding/json"
	"errors"
	"strings"

	"github.com/ansys/snps-ai-sharedtypes/pkg/logging"
	"github.com/ansys/snps-ai-sharedtypes/pkg/sharedtypes"
)

// Stream functions return their output as a channel of strings. An error inside
// such a stream is sent as a single chunk of the form
//
//	$&$error$&$:$&$<payload>$&$
//
// where the payload is the JSON-encoded sharedtypes.ErrorResponse. Older
// producers send plain text as payload; ParseStreamError still accepts it.
const (
	streamErrorPrefix = "$&$error$&$:$&$"
	streamErrorSuffix = "$&$"
)

// StreamErrorChunk reports the error (see Report) and encodes it as a stream error chunk.
func StreamErrorChunk(ctx *logging.ContextMap, err error) string {
	resp := ToInternal(ctx, err)
	data, marshalErr := json.Marshal(resp)
	if marshalErr != nil {
		return streamErrorPrefix + resp.Message + streamErrorSuffix
	}
	return streamErrorPrefix + string(data) + streamErrorSuffix
}

// IsStreamError reports whether a stream chunk contains an error.
func IsStreamError(chunk string) bool {
	return strings.Contains(chunk, streamErrorPrefix)
}

// ParseStreamError extracts the error from a stream chunk. Plain-text payloads
// (legacy producers) are classified with the fallback reason. Returns false if
// the chunk does not contain an error.
func ParseStreamError(chunk string, fallback Reason) (*Error, bool) {
	start := strings.Index(chunk, streamErrorPrefix)
	if start < 0 {
		return nil, false
	}
	payload := chunk[start+len(streamErrorPrefix):]
	if end := strings.LastIndex(payload, streamErrorSuffix); end >= 0 {
		payload = payload[:end]
	}

	var resp sharedtypes.ErrorResponse
	if err := json.Unmarshal([]byte(payload), &resp); err == nil && resp.Reason != "" {
		return FromResponse(&resp), true
	}
	return New(fallback).Wrap(errors.New(payload)), true
}
