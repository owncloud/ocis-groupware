// Package source holds the types a migration source hands to the runner in
// package migrate. A source reads one kind of installation, such as the
// classic ownCloud 10 database, and returns what it holds in these terms. It
// decides nothing about the data: what to skip, how to map users and where
// data goes is up to the runner.
package source

import "time"

// User is an account of the source installation.
type User struct {
	// ID is the source's user id, usually the login name.
	ID          string
	DisplayName string
	Email       string
	// Enabled is false for disabled and deleted accounts.
	Enabled bool
}

// Group is a group of the source with the ids of its members.
type Group struct {
	ID      string
	Members []string
}

// Calendar is one calendar. A system principal owns data the source
// generates, such as the birthday calendar.
type Calendar struct {
	// ID identifies the calendar to CalendarObjects and to shares. It is
	// opaque to the runner.
	ID    string
	Owner Principal
	URI   string
	// DisplayName, Description, Color and Timezone are empty when the source
	// holds nothing.
	DisplayName string
	Description string
	Color       string
	Timezone    string
	Order       int64
	// Components lists the supported component types, such as VEVENT.
	Components  []string
	Transparent bool
}

// Object is a calendar object, one iCalendar resource.
type Object struct {
	URI  string
	Data []byte
	// Type is the component type the object is indexed under, such as VEVENT.
	Type string
	UID  string
	// ETag and Size are what the source stored next to Data. They let a
	// source test check that the data arrived as stored.
	ETag string
	Size int64
}

// AddressBook is one address book.
type AddressBook struct {
	// ID identifies the address book to Cards and to shares.
	ID          string
	Owner       Principal
	URI         string
	DisplayName string
	Description string
}

// Card is one vCard resource.
type Card struct {
	URI  string
	Data []byte
	// Size is what the source stored next to Data.
	Size int64
}

// Subscription is a calendar subscription to an external iCalendar feed.
type Subscription struct {
	Owner       Principal
	URI         string
	Source      string
	DisplayName string
}

// ResourceKind says what a share points at.
type ResourceKind string

const (
	ResourceCalendar    ResourceKind = "calendar"
	ResourceAddressBook ResourceKind = "addressbook"
)

// Access is the level of a share.
type Access string

const (
	ReadOnly  Access = "read-only"
	ReadWrite Access = "read-write"
)

// Share gives Target access to a calendar or address book. A Public share
// has no recipient in the source installation; its Target is the owner. It is
// a public link, or with Federated a share to a user of another server.
type Share struct {
	Kind       ResourceKind
	ResourceID string
	Target     Principal
	Access     Access
	Public     bool
	// Federated marks a Public share whose recipient is a user of another
	// server rather than anyone with the link.
	Federated bool
	// ExcludedMembers lists the members of a group Target that the source
	// withholds the share from.
	ExcludedMembers []string
}

// AppToken is an app password. The source keeps only the digest.
type AppToken struct {
	User   string
	Name   string
	Digest string
	// LastActivity is zero when the token was never used.
	LastActivity time.Time
}

// Skipped is something the source holds and cannot express as a User,
// Calendar or the like. The runner lists it in the report under "not
// migrated".
type Skipped struct {
	What   string
	Owner  string
	Name   string
	Detail string
}
