variable "operation_namespace" {
  description = "Namespace of the notification operation available in your DevRev organization."
  type        = string
}

variable "operation_slug" {
  description = "Slug of the notification operation within that namespace."
  type        = string
}

resource "devrev_workflow_version" "example_workflow_version" {
  workflow_id = "don:integration:dvrv-us-1:devo/example:workflow/1"

  steps = [
    {
      name          = "Notify support"
      description   = "Sends a notification to the support team."
      reference_key = "notify_support"

      operation = {
        namespace = var.operation_namespace
        slug      = var.operation_slug
      }

      input_ports = [
        {
          name = "input"
          type = "default"
          schema = {
            type = "field_descriptor"
            field_descriptors = [
              {
                text = {
                  name          = "message"
                  default_value = "A request needs support."
                }
              },
            ]
          }
        },
      ]
    },
  ]
}
