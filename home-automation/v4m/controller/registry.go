package main

import "sync"

// deviceRegistry is a concurrency-safe in-memory cache of the registrations table,
// shared by the AMQP consumer goroutine and the HTTP handlers.
type deviceRegistry struct {
	mu sync.RWMutex
	m  map[string]Device
}

func newRegistry() *deviceRegistry {
	return &deviceRegistry{m: map[string]Device{}}
}

// Get returns the device for the given GUID and whether it was found.
func (r *deviceRegistry) Get(guid string) (Device, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	d, ok := r.m[guid]
	return d, ok
}

// Name returns the device name, or "" for an unknown GUID.
func (r *deviceRegistry) Name(guid string) string {
	d, _ := r.Get(guid)
	return d.Name
}

// Set stores or replaces a device.
func (r *deviceRegistry) Set(guid string, d Device) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.m[guid] = d
}

// Refresh re-reads one device from the database after a write, adding, replacing
// or removing its entry. The lock is held across the read so concurrent writers
// cannot leave an older row behind.
func (r *deviceRegistry) Refresh(db *DB, guid string) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if d, ok := db.getDevice(guid); ok {
		r.m[guid] = d
		return
	}
	delete(r.m, guid)
}
