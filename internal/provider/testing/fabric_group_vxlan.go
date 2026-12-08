// Copyright (c) 2026 Cisco Systems, Inc. and its affiliates
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, You can obtain one at https://mozilla.org/MPL/2.0/.
//
// SPDX-License-Identifier: MPL-2.0

package testing

import "terraform-provider-nd/internal/manage/resource_fabric_common"

// FabricGroupVxlanResource selects the VXLAN fabric group acceptance test template.
func FabricGroupVxlanResource(model *resource_fabric_common.NDFCFabricCommonModel) *FabricTestResource {
	return &FabricTestResource{
		TemplateName: "ND_FABRIC_GROUP_VXLAN_RSC",
		TemplateKey:  "FabricGroupVxlan",
		Model:        model,
	}
}
