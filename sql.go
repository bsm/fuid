package fuid

import (
	"bytes"
	"database/sql/driver"
	"encoding/json"
	"fmt"
)

var jsonNull = []byte("null")

// Scan implements sql.Scanner.
func (fu *FUID) Scan(src interface{}) error {
	switch src := src.(type) {
	case nil:
		return nil

	case string:
		// if an empty value comes from a table, we return Nil
		if src == "" {
			return nil
		}

		// see Parse for required string format
		u, err := Parse(src)
		if err != nil {
			return fmt.Errorf("Scan: %v", err)
		}

		*fu = u

	case []byte:
		// if an empty value comes from a table, we return Nil
		if len(src) == 0 {
			return nil
		}

		// assumes a simple slice of bytes if 16 bytes
		// otherwise attempts to parse
		if len(src) == 16 {
			copy((*fu)[:], src)
			return nil
		}

		u, err := ParseBytes(src)
		if err != nil {
			return err
		}

		*fu = u

	default:
		return fmt.Errorf("Scan: unable to scan type %T into FUID", src)
	}

	return nil
}

// Value implements sql.Valuer.
func (fu FUID) Value() (driver.Value, error) {
	return fu.UUID().String(), nil
}

// NullFUID represents a FUID that may be null.
type NullFUID struct {
	FUID  FUID
	Valid bool // Valid is true if FUID is not NULL
}

// MarshalBinary implements encoding.BinaryMarshaler.
func (nu NullFUID) MarshalBinary() ([]byte, error) {
	if nu.Valid {
		return nu.FUID[:], nil
	}

	return []byte(nil), nil
}

// UnmarshalBinary implements encoding.BinaryUnmarshaler.
func (nu *NullFUID) UnmarshalBinary(data []byte) error {
	if len(data) != 16 {
		return fmt.Errorf("invalid FUID (got %d bytes)", len(data))
	}
	copy(nu.FUID[:], data)
	nu.Valid = true
	return nil
}

// MarshalText implements encoding.TextMarshaler.
func (nu NullFUID) MarshalText() ([]byte, error) {
	if nu.Valid {
		return nu.FUID.MarshalText()
	}

	return jsonNull, nil
}

// UnmarshalText implements encoding.TextUnmarshaler.
func (nu *NullFUID) UnmarshalText(data []byte) error {
	id, err := ParseBytes(data)
	if err != nil {
		nu.Valid = false
		return err
	}
	nu.FUID = id
	nu.Valid = true
	return nil
}

// MarshalJSON implements json.Marshaler.
func (nu NullFUID) MarshalJSON() ([]byte, error) {
	if nu.Valid {
		return json.Marshal(nu.FUID)
	}

	return jsonNull, nil
}

// UnmarshalJSON implements json.Unmarshaler.
func (nu *NullFUID) UnmarshalJSON(data []byte) error {
	if bytes.Equal(data, jsonNull) {
		*nu = NullFUID{}
		return nil // valid null UUID
	}
	err := json.Unmarshal(data, &nu.FUID)
	nu.Valid = err == nil
	return err
}
