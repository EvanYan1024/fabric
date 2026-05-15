/*
Copyright IBM Corp. All Rights Reserved.

SPDX-License-Identifier: Apache-2.0
*/

package pkcs11

import "time"

const (
	defaultCreateSessionRetries    = 10
	defaultCreateSessionRetryDelay = 100 * time.Millisecond
	defaultSessionCacheSize        = 30
)

// PKCS11Opts contains options for the P11Factory
type PKCS11Opts struct {
	// Default algorithms when not specified (Deprecated?)
	Security int    `json:"security"`
	Hash     string `json:"hash"`

	// PKCS11 options
	Library        string         `json:"library"`
	Label          string         `json:"label"`
	Pin            string         `json:"pin"`
	SoftwareVerify bool           `json:"softwareverify,omitempty"`
	Immutable      bool           `json:"immutable,omitempty"`
	AltID          string         `json:"altid,omitempty"`
	KeyIDs         []KeyIDMapping `json:"keyids,omitempty" mapstructure:"keyids"`

	// SessionCacheSize bounds the number of PKCS#11 sessions that can be
	// concurrently checked out (in-flight) from the Provider. When the
	// limit is reached, callers of getSession block until an in-flight
	// session is returned via returnSession or closed via closeSession.
	// A value of 0 selects defaultSessionCacheSize; a negative value
	// disables the bound entirely (matching pre-bounded behaviour).
	SessionCacheSize int `json:"sessionCacheSize,omitempty" yaml:"SessionCacheSize" mapstructure:"sessionCacheSize"`

	// sessionCacheSize holds the resolved effective value used internally
	// by New() after applying defaults. It is not part of the user-facing
	// API; external callers configure the bound via SessionCacheSize above.
	sessionCacheSize        int
	createSessionRetries    int
	createSessionRetryDelay time.Duration
}

// A KeyIDMapping associates the CKA_ID attribute of a cryptoki object with a
// subject key identifer.
type KeyIDMapping struct {
	SKI string `json:"ski,omitempty"`
	ID  string `json:"id,omitempty"`
}
