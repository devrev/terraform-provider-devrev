resource "devrev_ai_agent" "example_ai_agent" {
  name         = "Support Assistant"
  goal         = "Answer product support questions and direct customers to relevant help articles."
  guidance     = "Use support articles and cite the sources you use."
  access_level = "internal"

  knowledge = {
    include_all_objects = false
    objects = [
      {
        object_type = "article"
        enabled     = true
      }
    ]
  }

  guardrails = [
    {
      type            = "topic_boundary"
      applies_to      = ["input", "output"]
      enabled         = true
      default_message = "I can help with product support questions."
      topic_boundary = {
        topic_name  = "Product support"
        description = "Stay within product support topics."
      }
    }
  ]

  response_options = {
    citations = "inline"
    streaming = "final_response"
  }
}
