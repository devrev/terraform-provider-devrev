# Terraform Provider for DevRev

## Quick start

You’ll need Terraform and a DevRev authorization token for the organization you want to manage.

### Set your token

Set `DEVREV_TOKEN` in your shell or CI secret store. The provider connects to `https://api.devrev.ai` by default. Set `DEVREV_HOST` if you use a different DevRev API endpoint.

### Create a Terraform configuration

The following is an example to get started:

```hcl
terraform {
  required_providers {
    devrev = {
      source = "registry.terraform.io/devrev/devrev"
    }
  }
}

provider "devrev" {}

resource "devrev_workflow" "example" {
  title       = "Example Workflow"
  description = "Workflow that's managed by Terraform."
  labels      = ["example"]
}
```

## Reference

- [Provider configuration](docs/index.md)
- [Resource documentation](docs/resources)
- [Data source documentation](docs/data-sources)
- [Terraform examples](examples)
