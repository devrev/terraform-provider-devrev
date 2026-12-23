resource "devrev_ai_agent" "example_ai_agent" {
  name = "Support Assistant"
  goal = "Answer product support questions and direct customers to relevant help articles."
}

resource "devrev_ai_agent_version" "example_ai_agent_version" {
  ai_agent_id = devrev_ai_agent.example_ai_agent.id
}
