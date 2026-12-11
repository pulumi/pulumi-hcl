// Copyright 2026, Pulumi Corporation.
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package tfcompat_test

import (
	"testing"

	"github.com/pulumi/pulumi-hcl/tests/testutil/tfcompat"
	"github.com/pulumi/pulumi-hcl/tests/testutil/tfcompat/providers"
)

// TestL2ProviderSharedTypePrefix pins that when two declared providers both
// serve the "simple_*" types, each block runs against the provider that its
// `provider` meta-argument selects, or else the provider that its type prefix
// implies.
func TestL2ProviderSharedTypePrefix(t *testing.T) {
	t.Parallel()
	tfcompat.RunCase(t, "l2_provider_shared_type_prefix", tfcompat.Case{
		Providers: []tfcompat.Provider{
			{Name: "simple", Factory: providers.SimpleProvider},
			{Name: "simple-beta", Factory: providers.SimpleProvider},
		},
	})
}
