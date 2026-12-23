resource "devrev_workflow" "example_workflow" {
  title       = "Support Request Notifications"
  description = "Sends a notification to the support team for each new request."
  labels      = ["support", "notifications"]
}
