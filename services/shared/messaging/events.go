package messaging

const (
	RegistrationCreatedSubject = "registration.created"
	TicketWorkersQueue         = "ticket-workers"
)

type RegistrationCreated struct {
	BookingRef     string `json:"bookingRef"`
	EventID        string `json:"eventId"`
	EventTitle     string `json:"eventTitle"`
	DateVenueLabel string `json:"dateVenueLabel"`
	EventDate      string `json:"eventDate"`
	UserID         string `json:"userId"`
	UserName       string `json:"userName"`
	StudentNumber  string `json:"studentNumber"`
}
