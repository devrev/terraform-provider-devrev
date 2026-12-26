variable "prepare_message_operation" {
  description = "DevRev operation that accepts a request with a subject field and outputs a message."
  type = object({
    namespace = string
    slug      = string
  })
}

variable "send_message_operation" {
  description = "DevRev operation that accepts a message and sends it using the slack_connection keyring."
  type = object({
    namespace = string
    slug      = string
  })
}

variable "slack_connection_reference" {
  description = "Reference to the Slack connection in your DevRev organization."
  type        = string
}

resource "devrev_workflow" "example_workflow" {
  title       = "Support Request Notifications"
  description = "Sends a notification to the support team for each new request."
  labels      = ["support", "notifications"]
}

resource "devrev_workflow_version" "example_workflow_version" {
  workflow_id = devrev_workflow.example_workflow.id

  steps = [
    {
      name          = "Prepare message"
      reference_key = "prepare_message"
      description   = "Builds the notification message."

      operation = var.prepare_message_operation

      input_ports = [
        {
          name         = "request"
          display_name = "Request"
          type         = "default"
        }
      ]
      input_values = [
        {
          port_name = "request"
          fields = [
            {
              name = "subject"
              value = {
                type  = "literal"
                value = "New support request"
              }
            }
          ]
        }
      ]

      output_ports = [
        {
          name         = "message"
          display_name = "Message"
          type         = "default"
        }
      ]
      next_steps = [
        {
          port_name               = "message"
          next_port_name          = "message"
          next_step_reference_key = "send_message"
        }
      ]

      assertion_config = {
        assertions = [
          {
            name      = "Message includes a subject"
            condition = "The notification message includes a subject."
            type      = "natural_language"
            severity  = "warn"
          }
        ]
        action_handler = {
          type = "workflow"
        }
      }
      system_options = {
        execution_timeout = 30
      }
      ui_metadata = {
        position = {
          x = 120
          y = 80
        }
      }
    },
    {
      name          = "Send message"
      reference_key = "send_message"
      description   = "Sends the notification to the support channel."

      operation = var.send_message_operation
      input_ports = [
        {
          name         = "message"
          display_name = "Message"
          type         = "default"
        }
      ]
      keyrings = [
        {
          name      = "slack_connection"
          reference = var.slack_connection_reference
        }
      ]
      ui_metadata = {
        position = {
          x = 400
          y = 80
        }
      }
    }
  ]
}
