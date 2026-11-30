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
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/fil-forge/versitygw/internal/httpctx"
	"github.com/fil-forge/versitygw/s3err"
	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
)

func TestRejectPathAboveRoot(t *testing.T) {
	invalidURI := s3err.GetAPIError(s3err.ErrInvalidURI)
	tests := []struct {
		name    string
		host    string
		uri     string
		wantErr error
	}{
		{name: "plain path", host: "gateway", uri: "/bucket/object"},
		{name: "dot dot climbing to the root", host: "gateway", uri: "/bucket/../key"},
		{name: "empty segments climbed over", host: "gateway", uri: "/bucket/x//../../key"},
		{name: "dot dot above the root", host: "gateway", uri: "/bucket/../../key", wantErr: invalidURI},
		{name: "dot dot above the root without a bucket", host: "gateway", uri: "/..", wantErr: invalidURI},
		{name: "empty segments don't count", host: "gateway", uri: "/bucket//../../key", wantErr: invalidURI},
		{name: "backslash dot dot climbing to the root", host: "gateway", uri: "/bucket/..%5Ckey"},
		{name: "backslash separated dot dot above the root", host: "gateway", uri: "/bucket/x%5C..%5C..%5C..%5Ckey", wantErr: invalidURI},
		{name: "escaped dot dot above the root", host: "gateway", uri: "/bucket/.%2e/%2E%2E/key", wantErr: invalidURI},
		{name: "virtual-hosted dot dot key", host: "bucket.example.com", uri: "/../key"},
		{name: "virtual-hosted dot dot above the root", host: "bucket.example.com", uri: "/../../key", wantErr: invalidURI},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var gotErr error
			app := fiber.NewWithCustomCtx(httpctx.NewCtx, fiber.Config{
				ErrorHandler: func(ctx fiber.Ctx, err error) error {
					gotErr = err
					return ctx.SendStatus(fiber.StatusBadRequest)
				},
			})
			// the order of the S3 server: DecodeURL, then the host-style
			// parser, then RejectPathAboveRoot
			app.Use(nextOnSuccess(DecodeURL))
			app.Use(HostStyleParser("example.com"))
			app.Use(nextOnSuccess(RejectPathAboveRoot))
			app.All("*", func(ctx fiber.Ctx) error { return nil })

			req := httptest.NewRequest(fiber.MethodGet, tt.uri, nil)
			req.Host = tt.host
			_, err := app.Test(req)
			assert.NoError(t, err)
			assert.True(t, errors.Is(gotErr, tt.wantErr), "got %v, want %v", gotErr, tt.wantErr)
		})
	}
}

// nextOnSuccess calls the next handler once handler succeeds, as
// controllers.WrapMiddleware does in the S3 server.
func nextOnSuccess(handler fiber.Handler) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		if err := handler(ctx); err != nil {
			return err
		}
		return ctx.Next()
	}
}
