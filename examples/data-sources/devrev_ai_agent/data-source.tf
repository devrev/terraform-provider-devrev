variable "ai_agent_id" {
  description = "The ID of an existing DevRev AI agent."
  type        = string
}

data "devrev_ai_agent" "example_ai_agent" {
  id = var.ai_agent_id
}

output "ai_agent_name" {
  value = data.devrev_ai_agent.example_ai_agent.name
}
