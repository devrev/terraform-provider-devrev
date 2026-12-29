resource "devrev_workflow" "example_workflow" {
  title       = "Support Request Notifications"
  description = "Sends a notification to the support team for each new request."
  labels      = ["support", "notifications"]
  tier        = 2

  service_account_id = "don:identity:dvrv-us-1:devo/example:sysu/1"
  space_id           = "don:core:dvrv-us-1:devo/example:space/1"
  tags = [
    {
      tag_id = "don:core:dvrv-us-1:devo/example:tag/1"
      value  = "support"
    },
  ]
}
