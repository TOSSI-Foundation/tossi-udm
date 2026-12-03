// SPDX-FileCopyrightText: 2026 coRAN LABS Private Limited
// SPDX-FileCopyrightText: 2026 TOSSI Foundation
// SPDX-License-Identifier: Apache-2.0

package context

// StatusNumbers gives the UDM's numbers for its status line: the UE contexts it holds.
func (c *UDMContext) StatusNumbers() []any {
	n := 0
	c.UdmUePool.Range(func(_, _ any) bool {
		n++
		return true
	})
	return []any{"ue_contexts", n}
}
