// Copyright IBM Corp. 2017, 2026
// SPDX-License-Identifier: MPL-2.0

package helm

import (
	"fmt"
	"testing"

	"github.com/hashicorp/terraform-plugin-testing/helper/resource"
)

func TestAccDataChart_metadata(t *testing.T) {
	const datasourceAddress = "data.helm_chart.test"

	resource.Test(t, resource.TestCase{
		ProtoV6ProviderFactories: protoV6ProviderFactories(),
		Steps: []resource.TestStep{{
			Config: fmt.Sprintf(`
				data "helm_chart" "test" {
					repository = %q
					chart      = "test-chart"
					version    = "1.2.3"
				}
			`, testRepositoryURL),
			Check: resource.ComposeAggregateTestCheckFunc(
				resource.TestCheckResourceAttr(datasourceAddress, "id", "test-chart"),
				resource.TestCheckResourceAttr(datasourceAddress, "name", "test-chart"),
				resource.TestCheckResourceAttr(datasourceAddress, "api_version", "v2"),
				resource.TestCheckResourceAttr(datasourceAddress, "home", ""),
				resource.TestCheckResourceAttr(datasourceAddress, "description", "This is a simple chart to use as a test fixture"),
				resource.TestCheckResourceAttr(datasourceAddress, "icon", ""),
				resource.TestCheckResourceAttr(datasourceAddress, "app_version", "1.19.5"),
				resource.TestCheckResourceAttr(datasourceAddress, "type", "application"),
				resource.TestCheckResourceAttr(datasourceAddress, "kube_version", ""),
				resource.TestCheckResourceAttr(datasourceAddress, "version", "1.2.3"),
			),
		}},
	})
}
