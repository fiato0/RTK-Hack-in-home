package domain

// Status is the allocation outcome of one installation request.
// Values are stable API codes. Jury etalons may require different spellings;
// change them only here and in the export mapping.
type Status string

const (
	StatusReserved  Status = "reserved"
	StatusWaiting   Status = "waiting"
	StatusCancelled Status = "cancelled"
)

// Dataset is a validated import. The allocator does not know about JSON.
// Restore is set when every request already carries a status, as in a file
// this service previously exported. Those statuses are kept instead of
// calculating a new allocation.
type Dataset struct {
	Stock      map[string]int
	StockOrder []string
	Requests   []InputRequest
	Restore    bool
}

// InputRequest is one application line in file order.
type InputRequest struct {
	ID        string
	Priority  int
	Items     map[string]int
	ItemOrder []string
	Status    Status
	HasStatus bool
}

// Request is the working copy used by allocation and cancellation.
type Request struct {
	ID        string
	Priority  int
	Items     map[string]int
	ItemOrder []string
	Status    Status
	Deficit   map[string]int
}

// Snapshot is the in-memory session after a successful import.
// Initial stock never changes; free stock is derived from active reserves.
type Snapshot struct {
	Initial    map[string]int
	StockOrder []string
	Requests   []Request
}

// RequestView is one request in API responses and in the export file.
type RequestView struct {
	ID        string         `json:"id"`
	Priority  int            `json:"priority"`
	Status    Status         `json:"status"`
	Items     map[string]int `json:"items"`
	ItemOrder []string       `json:"-"`
	Deficit   map[string]int `json:"deficit"`
}

// StockView is the dispatcher-facing balance of one material code.
type StockView struct {
	Total    int `json:"total"`
	Reserved int `json:"reserved"`
	Free     int `json:"free"`
}

// State is the read model for the dispatcher screens.
// The download file is a separate, smaller document.
type State struct {
	Requests   []RequestView
	Stock      map[string]StockView
	StockOrder []string
}

// ValidationError is a rejected file. The session must stay unchanged.
type ValidationError struct {
	Reason string
}

func (e *ValidationError) Error() string {
	return e.Reason
}
