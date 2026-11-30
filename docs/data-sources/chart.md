---
page_title: "helm: helm_chart"
sidebar_current: "docs-helm-chart"
description: |-
  Retrieves metadata for a Helm chart.
---
# Data Source: helm_chart

Use `helm_chart` to retrieve metadata for a chart without installing it. The data source exposes the chart metadata available from `helm show chart`.

```terraform
data "helm_chart" "example" {
  repository = "https://charts.example.com"
  chart      = "example"
  version    = "1.2.3"
}

output "chart_app_version" {
  value = data.helm_chart.example.app_version
}
```

## Schema

### Required

- `chart` (String) Chart name to retrieve. A path may be used.

### Optional

- `devel` (Boolean) Use chart development versions, too. Equivalent to version `>0.0.0-0`. If `version` is set, this is ignored.
- `keyring` (String) Location of public keys used for verification. Used only if `verify` is true.
- `pass_credentials` (Boolean) Pass credentials to all domains.
- `repository` (String) Repository where to locate the requested chart. If it is a URL, the chart is retrieved without adding the repository.
- `repository_ca_file` (String) The repository's CA file.
- `repository_cert_file` (String) The repository's cert file.
- `repository_key_file` (String) The repository's cert key file.
- `repository_password` (String, Sensitive) Password for HTTP basic authentication.
- `repository_username` (String) Username for HTTP basic authentication.
- `verify` (Boolean) Verify the chart package before loading it.
- `version` (String) Chart version to retrieve. If not specified, the latest version is retrieved. The resolved version is available in this attribute after the data source is read.

### Read-Only

- `api_version` (String) The chart API version.
- `app_version` (String) The chart's application version.
- `description` (String) A one-sentence description of the chart.
- `home` (String) The chart's home page.
- `icon` (String) The URL to an icon representing the chart.
- `id` (String) The chart name.
- `kube_version` (String) The version of Kubernetes required by the chart.
- `name` (String) The name of the chart.
- `type` (String) The chart type.
