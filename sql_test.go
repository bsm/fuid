package fuid_test

import (
	"bytes"
	"encoding/json"
	"testing"

	"github.com/bsm/fuid"
)

func TestFUIDScan(t *testing.T) {
	var u fuid.FUID

	t.Run("from raw bytes", func(t *testing.T) {
		if err := u.Scan([]byte{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16}); err != nil {
			t.Fatal("unexpected error", err)
		} else if exp, got := "AQIDBAUGBwgJCgsMDQ4PEA", u.String(); exp != got {
			t.Errorf("expected %q but got: %q", exp, got)
		}
	})

	t.Run("from strings", func(t *testing.T) {
		for _, c := range fixtures {
			if err := u.Scan(c.F); err != nil {
				t.Fatal("unexpected error", err)
			} else if exp, got := c.F, u.String(); exp != got {
				t.Errorf("expected %q but got: %q", exp, got)
			}
		}
	})

	t.Run("from UUID strings", func(t *testing.T) {
		for _, c := range fixtures {
			if err := u.Scan(c.U); err != nil {
				t.Fatal("unexpected error", err)
			} else if exp, got := c.F, u.String(); exp != got {
				t.Errorf("expected %q but got: %q", exp, got)
			}
		}
	})
}

func TestFUIDValue(t *testing.T) {
	var u fuid.FUID

	for _, c := range fixtures {
		if err := u.Scan(c.F); err != nil {
			t.Fatal("unexpected error", err)
		}

		val, err := u.Value()
		if err != nil {
			t.Fatal("unexpected error", err)
		}

		if exp, got := c.U, val; exp != got {
			t.Errorf("expected %q but got: %q", exp, got)
		}
	}
}

func TestNullFUIDMarshalText(t *testing.T) {
	tests := []struct {
		nullFUID fuid.NullFUID
	}{
		{
			nullFUID: fuid.NullFUID{},
		},
		{
			nullFUID: fuid.NullFUID{
				FUID:  fuid.MustParse("WCSV3oHUQbOlNGLc1qUZqA"),
				Valid: true,
			},
		},
	}
	for _, test := range tests {
		var uText []byte
		var uErr error
		nuText, nuErr := test.nullFUID.MarshalText()
		if test.nullFUID.Valid {
			uText, uErr = test.nullFUID.FUID.MarshalText()
		} else {
			uText = []byte("null")
		}
		if nuErr != uErr {
			t.Errorf("expected error %e, got %e", nuErr, uErr)
		}
		if !bytes.Equal(nuText, uText) {
			t.Errorf("expected text data %s, got %s", string(nuText), string(uText))
		}
	}
}

func TestNullFUIDUnmarshalText(t *testing.T) {
	tests := []struct {
		nullFUID fuid.NullFUID
	}{
		{
			nullFUID: fuid.NullFUID{},
		},
		{
			nullFUID: fuid.NullFUID{
				FUID:  fuid.MustParse("WCSV3oHUQbOlNGLc1qUZqA"),
				Valid: true,
			},
		},
	}
	for _, test := range tests {
		var uText []byte
		var uErr error
		nuText, nuErr := test.nullFUID.MarshalText()
		if test.nullFUID.Valid {
			uText, uErr = test.nullFUID.FUID.MarshalText()
		} else {
			uText = []byte("null")
		}
		if nuErr != uErr {
			t.Errorf("expected error %e, got %e", nuErr, uErr)
		}
		if !bytes.Equal(nuText, uText) {
			t.Errorf("expected text data %s, got %s", string(nuText), string(uText))
		}
	}
}

func TestNullFUIDMarshalBinary(t *testing.T) {
	tests := []struct {
		nullFUID fuid.NullFUID
	}{
		{
			nullFUID: fuid.NullFUID{},
		},
		{
			nullFUID: fuid.NullFUID{
				FUID:  fuid.MustParse("WCSV3oHUQbOlNGLc1qUZqA"),
				Valid: true,
			},
		},
	}
	for _, test := range tests {
		var uBinary []byte
		var uErr error
		nuBinary, nuErr := test.nullFUID.MarshalBinary()
		if test.nullFUID.Valid {
			uBinary, uErr = test.nullFUID.FUID.MarshalBinary()
		} else {
			uBinary = []byte(nil)
		}
		if nuErr != uErr {
			t.Errorf("expected error %e, got %e", nuErr, uErr)
		}
		if !bytes.Equal(nuBinary, uBinary) {
			t.Errorf("expected binary data %s, got %s", string(nuBinary), string(uBinary))
		}
	}
}

func TestNullFUIDMarshalJSON(t *testing.T) {
	jsonNull, _ := json.Marshal(nil)
	jsonUUID, _ := json.Marshal(fuid.MustParse("WCSV3oHUQbOlNGLc1qUZqA"))

	tests := []struct {
		nullFUID    fuid.NullFUID
		expected    []byte
		expectedErr error
	}{
		{
			nullFUID:    fuid.NullFUID{},
			expected:    jsonNull,
			expectedErr: nil,
		},
		{
			nullFUID: fuid.NullFUID{
				FUID:  fuid.MustParse(string(jsonUUID)),
				Valid: true,
			},
			expected:    []byte(`"WCSV3oHUQbOlNGLc1qUZqA"`),
			expectedErr: nil,
		},
	}
	for _, test := range tests {
		data, err := json.Marshal(&test.nullFUID)
		if err != test.expectedErr {
			t.Errorf("expected error %e, got %e", test.expectedErr, err)
		}
		if !bytes.Equal(data, test.expected) {
			t.Errorf("expected json data %s, got %s", string(test.expected), string(data))
		}
	}
}

func TestNullFUIDUnmarshalJSON(t *testing.T) {
	jsonNull, _ := json.Marshal(nil)
	jsonUUID, _ := json.Marshal(fuid.MustParse("WCSV3oHUQbOlNGLc1qUZqA"))

	var nu fuid.NullFUID
	err := json.Unmarshal(jsonNull, &nu)
	if err != nil || nu.Valid {
		t.Errorf("expected nil when unmarshaling null, got %s", err)
	}
	err = json.Unmarshal(jsonUUID, &nu)
	if err != nil || !nu.Valid {
		t.Errorf("expected nil when unmarshaling null, got %s", err)
	}
}
