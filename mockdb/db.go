package mockdb

import "sync"

var (
	Bookings       = map[string]map[string]interface{}{}
	BookingDetails = map[string]map[string]interface{}{}
	Mutex          sync.RWMutex
)
