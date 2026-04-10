package emailgateway

type WebhookEvent string

const (
	WebhookEventSent         WebhookEvent = "sent"
	WebhookEventDelivered    WebhookEvent = "delivered"
	WebhookEventOpened       WebhookEvent = "opened"
	WebhookEventClicked      WebhookEvent = "clicked"
	WebhookEventBounced      WebhookEvent = "bounced"
	WebhookEventUnsubscribed WebhookEvent = "unsubscribed"
	WebhookEventComplained   WebhookEvent = "complained"
	WebhookEventFailed       WebhookEvent = "failed"
)
