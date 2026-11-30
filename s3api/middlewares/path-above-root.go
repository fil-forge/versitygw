// Copyright 2023 Versity Software
// This file is licensed under the Apache License, Version 2.0
// (the "License"); you may not use this file except in compliance
// with the License.  You may obtain a copy of the License at
//
//   http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing,
// software distributed under the License is distributed on an
// "AS IS" BASIS, WITHOUT WARRANTIES OR CONDITIONS OF ANY
// KIND, either express or implied.  See the License for the
// specific language governing permissions and limitations
// under the License.

package middlewares

import (
	"strings"

	"github.com/fil-forge/versitygw/debuglogger"
	"github.com/fil-forge/versitygw/s3err"
	"github.com/gofiber/fiber/v3"
)

// RejectPathAboveRoot rejects a request path whose ".." segments climb
// above the root with InvalidURI, like S3 rejects it. It runs after
// DecodeURL and HostStyleParser, so the path is decoded and holds the
// bucket of a virtual-hosted request: "/../key" on the host of a bucket
// names the key "../key" of that bucket.
func RejectPathAboveRoot(ctx fiber.Ctx) error {
	if path := ctx.Path(); climbsAboveRoot(path) {
		debuglogger.Logf("the request path climbs above the root: %q", path)
		return s3err.GetAPIError(s3err.ErrInvalidURI)
	}
	return nil
}

// climbsAboveRoot reports whether resolving the ".." segments of path
// climbs above its root. S3 separates the segments at "\" as well as at
// "/" here, and doesn't count the empty ones, so "/bucket/..\..\key" and
// "/bucket//../../key" climb above it.
func climbsAboveRoot(path string) bool {
	depth := 0
	for seg := range strings.FieldsFuncSeq(path, func(r rune) bool { return r == '/' || r == '\\' }) {
		switch seg {
		case ".":
		case "..":
			depth--
			if depth < 0 {
				return true
			}
		default:
			depth++
		}
	}
	return false
}
