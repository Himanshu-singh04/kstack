// Copyright 2026 The Kstack Authors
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

package graph

import (
	"github.com/kstackhq/kstack/sidecar/graph/model"
	"github.com/kstackhq/kstack/sidecar/internal/services/memory"
)

func memoryCountsOf(counts []memory.Count) []*model.MemoryCount {
	out := make([]*model.MemoryCount, 0, len(counts))
	for _, item := range counts {
		out = append(out, &model.MemoryCount{ClusterID: item.ClusterID, Count: item.Count})
	}
	return out
}
